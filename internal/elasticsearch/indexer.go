package elasticsearch

import (
	"bytes"
	"context"
	"encoding/json"
	"io"
	"log"
	"sync/atomic"

	crawlerv1 "github.com/W4RD28/gocrawler/gen/go/crawler/v1"
	"github.com/elastic/go-elasticsearch/v9/esutil"
)

type IndexerServer struct {
	crawlerv1.UnimplementedIndexerServiceServer
	client *Client
}

func NewIndexerServer(client *Client) *IndexerServer {
	return &IndexerServer{
		client: client,
	}
}

func (s *IndexerServer) StreamPages(stream crawlerv1.IndexerService_StreamPagesServer) error {
	ctx := stream.Context()

	if err := s.client.EnsureIndex(ctx); err != nil {
		return err
	}

	bi, err := esutil.NewBulkIndexer(esutil.BulkIndexerConfig{
		Index:      s.client.index,
		Client:     s.client.es,
		NumWorkers: 2,
	})
	if err != nil {
		return err
	}
	var indexed, failed int32

	for {
		page, err := stream.Recv()
		if err == io.EOF {
			break
		}
		if err != nil {
			_ = bi.Close(ctx)
			return err
		}

		data, err := json.Marshal(page)
		if err != nil {
			atomic.AddInt32(&failed, 1)
			continue
		}

		err = bi.Add(ctx, esutil.BulkIndexerItem{
			Action:     "index",
			DocumentID: page.Url, // Use URL as ID to make re-crawls idempotent
			Body:       bytes.NewReader(data),
			OnSuccess: func(_ context.Context, _ esutil.BulkIndexerItem, _ esutil.BulkIndexerResponseItem) {
				atomic.AddInt32(&indexed, 1)
			},
			OnFailure: func(_ context.Context, item esutil.BulkIndexerItem, res esutil.BulkIndexerResponseItem, err error) {
				atomic.AddInt32(&failed, 1)
				if err != nil {
					log.Printf("bulk index error for %s: %v", item.DocumentID, err)
				} else {
					log.Printf("bulk index failed for %s: %s", item.DocumentID, res.Error.Reason)
				}
			},
		})
		if err != nil {
			atomic.AddInt32(&failed, 1)
		}
	}

	if err := bi.Close(ctx); err != nil {
		return err
	}

	return stream.SendAndClose(&crawlerv1.IndexSummary{
		IndexedCount: atomic.LoadInt32(&indexed),
		FailedCount:  atomic.LoadInt32(&failed),
	})
}

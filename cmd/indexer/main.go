package main

import (
	"context"
	"encoding/json"
	"errors"
	"log"
	"net"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	crawlerv1 "github.com/W4RD28/gocrawler/gen/go/crawler/v1"
	"github.com/W4RD28/gocrawler/internal/config"
	"github.com/W4RD28/gocrawler/internal/elasticsearch"
	"github.com/elastic/go-elasticsearch/v9/typedapi/types"
	"github.com/gin-gonic/gin"
	"google.golang.org/grpc"
)

type SearchResultDTO struct {
	URL     string  `json:"url"`
	Domain  string  `json:"domain"`
	Title   string  `json:"title"`
	Snippet string  `json:"snippet"`
	Score   float64 `json:"score"`
}

type indexedPage struct {
	URL     string `json:"url"`
	Domain  string `json:"domain"`
	Title   string `json:"title"`
	Content string `json:"content"`
}

func main() {
	cfg := config.Load()
	grpcPort := cfg.IndexerGRPCPort
	httpPort := cfg.HTTPPort
	esURL := cfg.ElasticsearchURL
	esIndex := cfg.ElasticsearchIndex

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	esClient, err := elasticsearch.NewClient(ctx, esURL, esIndex)
	if err != nil {
		log.Fatalf("elasticsearch init: %v", err)
	}
	if err := esClient.EnsureIndex(ctx); err != nil {
		log.Fatalf("ensure index: %v", err)
	}
	defer func() {
		shutdownCtx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()
		_ = esClient.Close(shutdownCtx)
	}()

	lis, err := net.Listen("tcp", ":"+grpcPort)
	if err != nil {
		log.Fatalf("listen grpc: %v", err)
	}

	grpcServer := grpc.NewServer()
	crawlerv1.RegisterIndexerServiceServer(grpcServer, elasticsearch.NewIndexerServer(esClient))

	go func() {
		log.Printf("indexer gRPC listening on :%s", grpcPort)
		if err := grpcServer.Serve(lis); err != nil {
			log.Fatalf("grpc serve: %v", err)
		}
	}()

	gin.SetMode(gin.ReleaseMode)
	router := gin.New()
	router.Use(gin.Logger(), gin.Recovery())

	router.Use(func(c *gin.Context) {
		c.Header("Access-Control-Allow-Origin", "*")
		c.Header("Access-Control-Allow-Methods", "GET, OPTIONS")
		c.Header("Access-Control-Allow-Headers", "Content-Type")
		if c.Request.Method == http.MethodOptions {
			c.AbortWithStatus(http.StatusNoContent)
			return
		}
		c.Next()
	})

	router.GET("/api/search", func(c *gin.Context) {
		q := c.Query("q")
		if q == "" {
			c.JSON(http.StatusBadRequest, gin.H{"error": "missing query parameter q"})
			return
		}

		res, err := esClient.ES().Search().
			Index(esClient.IndexName()).
			Query(&types.Query{
				MultiMatch: &types.MultiMatchQuery{
					Query:  q,
					Fields: []string{"title^2", "content"},
				},
			}).
			Highlight(&types.Highlight{
				PreTags:  []string{"<mark>"},
				PostTags: []string{"</mark>"},
				Fields: []map[string]types.HighlightField{
					{
						"content": {},
					},
				},
			}).
			Size(20).
			Do(c.Request.Context())
		if elasticsearch.IsIndexNotFound(err) {
			c.JSON(http.StatusOK, gin.H{
				"total":   0,
				"results": []SearchResultDTO{},
			})
			return
		}
		if err != nil {
			log.Printf("search error: %v", err)
			c.JSON(http.StatusInternalServerError, gin.H{"error": "search failed"})
			return
		}

		results := make([]SearchResultDTO, 0, len(res.Hits.Hits))
		for _, hit := range res.Hits.Hits {
			var doc indexedPage
			if err := json.Unmarshal(hit.Source_, &doc); err != nil {
				continue
			}

			var snippet string
			if frags, ok := hit.Highlight["content"]; ok && len(frags) > 0 {
				snippet = frags[0]
			} else if len(doc.Content) > 200 {
				snippet = doc.Content[:200] + "..."
			} else {
				snippet = doc.Content
			}

			var score float64
			if hit.Score_ != nil {
				score = float64(*hit.Score_)
			}

			results = append(results, SearchResultDTO{
				URL:     doc.URL,
				Domain:  doc.Domain,
				Title:   doc.Title,
				Snippet: snippet,
				Score:   score,
			})
		}

		var total int64
		if res.Hits.Total != nil {
			total = res.Hits.Total.Value
		}

		c.JSON(http.StatusOK, gin.H{
			"total":   total,
			"results": results,
		})
	})

	httpServer := &http.Server{
		Addr:    ":" + httpPort,
		Handler: router,
	}

	go func() {
		log.Printf("search HTTP API (Gin) listening on :%s", httpPort)
		if err := httpServer.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
			log.Fatalf("http serve: %v", err)
		}
	}()

	<-ctx.Done()
	log.Println("shutting down indexer...")

	grpcServer.GracefulStop()
	shutdownCtx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	_ = httpServer.Shutdown(shutdownCtx)
}

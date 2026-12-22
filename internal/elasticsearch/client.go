package elasticsearch

import (
	"context"
	"errors"
	"fmt"
	"strings"

	"github.com/elastic/go-elasticsearch/v9"
	"github.com/elastic/go-elasticsearch/v9/typedapi/types"
)

type Client struct {
	es    *elasticsearch.TypedClient
	index string
}

func NewClient(ctx context.Context, addr, index string) (*Client, error) {
	es, err := elasticsearch.NewTyped(
		elasticsearch.WithAddresses(addr),
	)
	if err != nil {
		return nil, fmt.Errorf("create es client: %w", err)
	}

	if _, err := es.Ping().Do(ctx); err != nil {
		return nil, fmt.Errorf("ping es at %s: %w", addr, err)
	}

	return &Client{es: es, index: index}, nil
}

func (c *Client) ES() *elasticsearch.TypedClient {
	return c.es
}

func (c *Client) IndexName() string {
	return c.index
}

func (c *Client) EnsureIndex(ctx context.Context) error {
	exists, err := c.es.Indices.Exists(c.index).Do(ctx)
	if err != nil {
		return fmt.Errorf("check index %s: %w", c.index, err)
	}
	if exists {
		return nil
	}

	_, err = c.es.Indices.Create(c.index).
		// ...your existing mappings/settings...
		Do(ctx)
	if err != nil {
		return fmt.Errorf("create index %s: %w", c.index, err)
	}
	return nil
}

func IsIndexNotFound(err error) bool {
	if err == nil {
		return false
	}
	var esErr *types.ElasticsearchError
	if errors.As(err, &esErr) && esErr.ErrorCause.Type == "index_not_found_exception" {
		return true
	}
	return strings.Contains(err.Error(), "index_not_found_exception")
}

func (c *Client) Close(ctx context.Context) error {
	return c.es.Close(ctx)
}

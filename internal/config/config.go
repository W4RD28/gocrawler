package config

import (
	"os"
	"strconv"
	"strings"
	"time"

	"github.com/joho/godotenv"
)

type Config struct {
	// Frontier
	FrontierGRPCPort string
	SeedURLs         []string
	DomainDelay      time.Duration
	MaxDepth         int32

	// Indexer
	IndexerGRPCPort    string
	HTTPPort           string
	ElasticsearchURL   string
	ElasticsearchIndex string

	// Crawler
	FrontierAddr      string
	IndexerAddr       string
	WorkerConcurrency int
}

func Load() Config {
	_ = godotenv.Load()

	return Config{
		FrontierGRPCPort:   getEnv("GRPC_FRONTIER_PORT", getEnv("GRPC_FRONTIER_PORT", "9091")),
		SeedURLs:           splitCSV(getEnv("SEED_URLS", "https://go.dev/doc/")),
		DomainDelay:        getDuration("DOMAIN_DELAY", 1*time.Second),
		MaxDepth:           int32(getInt("MAX_DEPTH", 3)),
		IndexerGRPCPort:    getEnv("GRPC_INDEXER_PORT", getEnv("GRPC_INDEXER_PORT", "9090")),
		HTTPPort:           getEnv("HTTP_PORT", "8080"),
		ElasticsearchURL:   getEnv("ELASTICSEARCH_URL", "http://localhost:9200"),
		ElasticsearchIndex: getEnv("ELASTICSEARCH_INDEX", "pages"),
		FrontierAddr:       getEnv("FRONTIER_ADDR", "localhost:9091"),
		IndexerAddr:        getEnv("INDEXER_ADDR", "localhost:9090"),
		WorkerConcurrency:  getInt("WORKER_CONCURRENCY", 4),
	}
}

func getEnv(key, fallback string) string {
	if val := os.Getenv(key); val != "" {
		return val
	}
	return fallback
}

func getInt(key string, fallback int) int {
	if val := os.Getenv(key); val != "" {
		if n, err := strconv.Atoi(val); err == nil {
			return n
		}
	}
	return fallback
}

func getDuration(key string, fallback time.Duration) time.Duration {
	if val := os.Getenv(key); val != "" {
		if d, err := time.ParseDuration(val); err == nil {
			return d
		}
	}
	return fallback
}

func splitCSV(raw string) []string {
	parts := strings.Split(raw, ",")
	out := make([]string, 0, len(parts))
	for _, p := range parts {
		if s := strings.TrimSpace(p); s != "" {
			out = append(out, s)
		}
	}
	return out
}

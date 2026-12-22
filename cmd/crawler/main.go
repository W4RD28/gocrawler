package main

import (
	"context"
	"errors"
	"fmt"
	"log"
	"os"
	"os/signal"
	"sync"
	"syscall"

	crawlerv1 "github.com/W4RD28/gocrawler/gen/go/crawler/v1"
	"github.com/W4RD28/gocrawler/internal/config"
	"github.com/W4RD28/gocrawler/internal/crawler"
	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials/insecure"
)

func main() {
	cfg := config.Load()
	frontierAddr := cfg.FrontierAddr
	indexerAddr := cfg.IndexerAddr
	concurrency := cfg.WorkerConcurrency

	// shutdown context
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	frontierConn, err := grpc.NewClient(frontierAddr, grpc.WithTransportCredentials(insecure.NewCredentials()))
	if err != nil {
		log.Fatalf("connect frontier: %v", err)
	}
	defer frontierConn.Close()

	indexerConn, err := grpc.NewClient(indexerAddr, grpc.WithTransportCredentials(insecure.NewCredentials()))
	if err != nil {
		log.Fatalf("connect indexer: %v", err)
	}
	defer indexerConn.Close()

	frontierClient := crawlerv1.NewFrontierServiceClient(frontierConn)
	indexerClient := crawlerv1.NewIndexerServiceClient(indexerConn)

	// launch worker pool
	var wg sync.WaitGroup
	for i := range concurrency {
		wg.Add(1)
		go func(id int) {
			defer wg.Done()
			w := crawler.NewWorker(fmt.Sprintf("worker-%d", id), frontierClient, indexerClient)
			if err := w.Run(ctx); err != nil && !errors.Is(err, context.Canceled) {
				log.Printf("worker-%d exited with error: %v", id, err)
			}
		}(i)
	}

	wg.Wait()
	log.Println("all crawler workers shut down cleanly")
}

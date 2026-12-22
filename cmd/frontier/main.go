package main

import (
	"context"
	"log"
	"net"
	"os"
	"os/signal"
	"syscall"
	"time"

	crawlerv1 "github.com/W4RD28/gocrawler/gen/go/crawler/v1"
	"github.com/W4RD28/gocrawler/internal/config"
	"github.com/W4RD28/gocrawler/internal/frontier"
	"google.golang.org/grpc"
)

func main() {
	cfg := config.Load()

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	lis, err := net.Listen("tcp", ":"+cfg.FrontierGRPCPort)
	if err != nil {
		log.Fatalf("listen frontier grpc: %v", err)
	}

	grpcServer := grpc.NewServer()
	frontierSrv := frontier.NewServer(cfg.SeedURLs, 1*time.Second, 3)
	crawlerv1.RegisterFrontierServiceServer(grpcServer, frontierSrv)

	go func() {
		log.Printf("frontier gRPC listening on :%s (seeds: %v)", cfg.FrontierGRPCPort, cfg.SeedURLs)
		if err := grpcServer.Serve(lis); err != nil {
			log.Fatalf("frontier serve: %v", err)
		}
	}()

	<-ctx.Done()
	log.Println("shutting down frontier...")
	grpcServer.GracefulStop()
}

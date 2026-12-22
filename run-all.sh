#!/usr/bin/env bash
set -euo pipefail

PIDS=()

cleanup() {
  echo ""
  echo "Shutting down Go services..."
  for pid in "${PIDS[@]}"; do
    if kill -0 "$pid" 2>/dev/null; then
      kill "$pid" 2>/dev/null || true
    fi
  done
  wait 2>/dev/null || true
  echo "Stopped."
}
trap cleanup INT TERM EXIT

# Start frontier & indexer first
go run ./cmd/frontier 2>&1 | sed 's/^/[frontier] /' &
PIDS+=($!)

go run ./cmd/indexer 2>&1 | sed 's/^/[indexer]  /' &
PIDS+=($!)

echo "Waiting for gRPC servers..."
until (echo >/dev/tcp/127.0.0.1/9091) 2>/dev/null && (echo >/dev/tcp/127.0.0.1/9090) 2>/dev/null; do
  sleep 0.5
done
echo "gRPC servers are ready."

go run ./cmd/crawler 2>&1 | sed 's/^/[crawler]  /' &
PIDS+=($!)
echo "App services running (Ctrl+C to stop)."
echo "Search API: http://localhost:8080/api/search?q=modules"
echo ""

wait

# gocrawler

A distributed web crawler and full-text search service written in Go. It uses gRPC for inter-service communication between the crawler workers, frontier, and indexer, and stores parsed documents in Elasticsearch v9 for full-text search via a Gin HTTP API.

## Architecture

The stack is split into three Go services backed by Elasticsearch:

- **Frontier (`cmd/frontier`)** — Manages the URL queue, enforces `MAX_DEPTH` and per-domain crawl delays, and coordinates work with crawler workers over gRPC.
- **Crawler (`cmd/crawler`)** — Concurrent worker pool that fetches static HTML via `net/http`, extracts text and `<a href>` links using `golang.org/x/net/html`, sanitizes UTF-8 before gRPC marshaling, and streams `PageDocument` records to the indexer.
- **Indexer (`cmd/indexer`)** — Receives streamed pages over gRPC and writes them to Elasticsearch using `esutil.BulkIndexer` (using the page URL as the document ID for idempotent re-crawls). Also exposes the `/api/search` HTTP endpoint via Gin with title boosting (`title^2`) and content highlighting.

```text
[ Frontier ] <--gRPC--> [ Crawler Workers ] --gRPC stream--> [ Indexer ] --> [ Elasticsearch v9 ]
                                                                   ^
                                                             GET /api/search
```

## Tech Stack

- **Language:** Go
- **RPC:** gRPC (`crawlerv1`)
- **HTTP API:** Gin
- **Search:** Elasticsearch v9 (Typed Client + `esutil.BulkIndexer`)
- **Parsing:** `net/http`, `golang.org/x/net/html`
- **Deployment:** Docker Compose

## Quick Start

1. **Configure `.env`** in the repository root:

   ```dotenv
   SEED_URLS=https://go.dev/doc/
   MAX_DEPTH=2
   DOMAIN_DELAY=1s
   WORKER_CONCURRENCY=4
   ELASTICSEARCH_URL=http://elasticsearch:9200
   ELASTICSEARCH_INDEX=pages
   INDEXER_GRPC_PORT=9090
   FRONTIER_GRPC_PORT=9091
   HTTP_PORT=8080
   ```

2. **Start the stack:**

   ```bash
   docker compose --env-file .env -f deploy/docker-compose.yml up --build -d
   ```

   > **Note:** When changing environment variables like `SEED_URLS` or `MAX_DEPTH`, recreate the affected container with `up -d --force-recreate frontier` (not `restart`) so Docker Compose reloads `.env`.

3. **Query the Search API:**

   ```bash
   curl "http://localhost:8080/api/search?q=goroutines"
   ```

## Operational Notes

- **Self-healing index management:** The indexer calls `EnsureIndex` on startup and at the start of each `StreamPages` gRPC stream, so deleting the index while services are running won't crash workers or drop your mappings. If `/pages` doesn't exist yet during a search request, `/api/search` catches `index_not_found_exception` and returns `200 OK` with empty results instead of a `500`.
- **Encoding resilience:** All string fields are passed through `strings.ToValidUTF8` before gRPC marshaling to prevent worker crashes on pages with legacy encodings or malformed byte sequences.
- **Inspecting Elasticsearch directly:**
  ```bash
  # Check total indexed documents
  curl -s http://localhost:9200/pages/_count | jq

  # Watch live indexing progress
  watch -n 5 'curl -s http://localhost:9200/pages/_count'
  ```
- **Resetting the index:**
  ```bash
  curl -X DELETE http://localhost:9200/pages
  ```

## Optional Web UI

A minimal React/Vite frontend served via Nginx (`web/`) is included in Docker Compose on port `3000` purely as a quick search interface. Nginx proxies `/api/` requests straight to the indexer container (`http://indexer:8080`).

## Limitations & Future Improvements

- **Static HTML only:** The crawler uses `net/http` and `html.Parse`, so it cannot execute JavaScript on SPAs or dynamically rendered pages. Support for headless rendering (`chromedp` / Playwright) is planned for a future iteration.
- **No anti-bot bypassing:** Sites behind strict bot protection or Cloudflare challenges will fail or return empty content.
- **Domain scoping:** At high `MAX_DEPTH` values, the URL queue grows exponentially—consider keeping `MAX_DEPTH` low (e.g., `2`–`3`) during local testing.
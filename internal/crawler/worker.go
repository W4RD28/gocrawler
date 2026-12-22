package crawler

import (
	"context"
	"log"
	"net/http"
	"net/url"
	"strings"
	"time"

	crawlerv1 "github.com/W4RD28/gocrawler/gen/go/crawler/v1"
	"golang.org/x/net/html"
)

type Worker struct {
	id       string
	frontier crawlerv1.FrontierServiceClient
	indexer  crawlerv1.IndexerServiceClient
	http     *http.Client
}

func NewWorker(id string, frontier crawlerv1.FrontierServiceClient, indexer crawlerv1.IndexerServiceClient) *Worker {
	return &Worker{
		id:       id,
		frontier: frontier,
		indexer:  indexer,
		http:     &http.Client{Timeout: 10 * time.Second},
	}
}

func (w *Worker) Run(ctx context.Context) error {
	stream, err := w.indexer.StreamPages(ctx)
	if err != nil {
		return err
	}
	defer func() {
		if summary, err := stream.CloseAndRecv(); err == nil {
			log.Printf("worker %s flushed: %d indexed, %d failed", w.id, summary.IndexedCount, summary.FailedCount)
		}
	}()

	for {
		select {
		case <-ctx.Done():
			return ctx.Err()
		default:
		}

		target, err := w.frontier.GetNextURL(ctx, &crawlerv1.WorkerInfo{WorkerId: w.id})
		if err != nil {
			log.Printf("get next url error: %v", err)
			time.Sleep(time.Second)
			continue
		}

		if target.ShouldWait {
			time.Sleep(time.Duration(target.WaitMs) * time.Millisecond)
			continue
		}

		title, content, links, status, err := w.fetchAndParse(ctx, target.Url)
		if err != nil {
			_, _ = w.frontier.ReportResult(ctx, &crawlerv1.CrawlResult{
				Url:          target.Url,
				StatusCode:   int32(status),
				ErrorMessage: sanitizeUTF8(err.Error()),
			})
			continue
		}

		err = stream.Send(&crawlerv1.PageDocument{
			Url:           sanitizeUTF8(target.Url),
			Domain:        sanitizeUTF8(target.Domain),
			Title:         sanitizeUTF8(title),
			Content:       sanitizeUTF8(content),
			CrawledAtUnix: time.Now().Unix(),
		})
		if err != nil {
			log.Printf("worker %s failed to send %s: %v", w.id, target.Url, err)
			continue
		}

		for i, l := range links {
			links[i] = sanitizeUTF8(l)
		}
		_, _ = w.frontier.ReportResult(ctx, &crawlerv1.CrawlResult{
			Url:            target.Url,
			StatusCode:     int32(status),
			DiscoveredUrls: links,
		})
	}
}

func (w *Worker) fetchAndParse(ctx context.Context, rawURL string) (title, content string, links []string, status int, err error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, rawURL, nil)
	if err != nil {
		return "", "", nil, 0, err
	}
	req.Header.Set("User-Agent", "GoCrawler/1.0")

	resp, err := w.http.Do(req)
	if err != nil {
		return "", "", nil, 0, err
	}
	defer resp.Body.Close()
	ct := resp.Header.Get("Content-Type")
	if ct != "" && !strings.Contains(ct, "text/html") {
		return "", "", nil, resp.StatusCode, nil
	}

	baseURL, err := url.Parse(rawURL)
	if err != nil {
		return "", "", nil, resp.StatusCode, err
	}

	doc, err := html.Parse(resp.Body)
	if err != nil {
		return "", "", nil, resp.StatusCode, err
	}

	var b strings.Builder
	var walk func(*html.Node)
	walk = func(n *html.Node) {
		if n.Type == html.ElementNode {
			switch n.Data {
			case "script", "style", "noscript", "iframe", "svg", "nav", "header", "footer":
				return
			case "title":
				if n.FirstChild != nil {
					title = strings.TrimSpace(n.FirstChild.Data)
				}
				return
			case "a":
				for _, a := range n.Attr {
					if a.Key == "href" {
						if resolved, err := baseURL.Parse(strings.TrimSpace(a.Val)); err == nil {
							if resolved.Scheme == "http" || resolved.Scheme == "https" {
								resolved.Fragment = ""
								links = append(links, resolved.String())
							}
						}
					}
				}
			}
		}

		if n.Type == html.TextNode {
			if txt := strings.TrimSpace(n.Data); txt != "" {
				b.WriteString(txt)
				b.WriteByte(' ')
			}
		}

		for c := n.FirstChild; c != nil; c = c.NextSibling {
			walk(c)
		}
	}
	walk(doc)

	return title, strings.TrimSpace(b.String()), links, resp.StatusCode, nil
}

func sanitizeUTF8(s string) string {
	return strings.ToValidUTF8(s, "")
}

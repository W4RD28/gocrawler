package frontier

import (
	"context"
	"net/url"
	"strings"
	"sync"
	"time"

	crawlerv1 "github.com/W4RD28/gocrawler/gen/go/crawler/v1"
)

type queueItem struct {
	rawURL string
	domain string
	depth  int32
}

type Server struct {
	crawlerv1.UnimplementedFrontierServiceServer

	mu            sync.Mutex
	queue         []queueItem
	seen          map[string]struct{}
	lastCrawled   map[string]time.Time
	allowedDomain string
	domainDelay   time.Duration
	maxDepth      int32
}

func NewServer(seedURLs []string, domainDelay time.Duration, maxDepth int32) *Server {
	s := &Server{
		seen:        make(map[string]struct{}),
		lastCrawled: make(map[string]time.Time),
		domainDelay: domainDelay,
		maxDepth:    maxDepth,
	}

	for _, raw := range seedURLs {
		if u, err := url.Parse(raw); err == nil && u.Host != "" {
			if s.allowedDomain == "" {
				s.allowedDomain = u.Host
			}
			s.enqueueLocked(raw, u.Host, 0)
		}
	}

	return s
}

func (s *Server) enqueueLocked(rawURL, domain string, depth int32) {
	// Strip fragments (#section) so we don't crawl the same page twice
	if u, err := url.Parse(rawURL); err == nil {
		u.Fragment = ""
		rawURL = u.String()
	}

	if _, exists := s.seen[rawURL]; exists {
		return
	}
	s.seen[rawURL] = struct{}{}
	s.queue = append(s.queue, queueItem{
		rawURL: rawURL,
		domain: domain,
		depth:  depth,
	})
}

func (s *Server) GetNextURL(_ context.Context, _ *crawlerv1.WorkerInfo) (*crawlerv1.CrawlTarget, error) {
	s.mu.Lock()
	defer s.mu.Unlock()

	if len(s.queue) == 0 {
		return &crawlerv1.CrawlTarget{
			ShouldWait: true,
			WaitMs:     1000,
		}, nil
	}

	now := time.Now()
	bestIdx := -1
	minWait := s.domainDelay

	for i, item := range s.queue {
		last, seenDomain := s.lastCrawled[item.domain]
		if !seenDomain || now.Sub(last) >= s.domainDelay {
			bestIdx = i
			break
		}
		if remaining := s.domainDelay - now.Sub(last); remaining < minWait {
			minWait = remaining
		}
	}

	// All queued domains are currently in cooldown
	if bestIdx == -1 {
		waitMs := int32(minWait.Milliseconds())
		if waitMs < 100 {
			waitMs = 100
		}
		return &crawlerv1.CrawlTarget{
			ShouldWait: true,
			WaitMs:     waitMs,
		}, nil
	}

	item := s.queue[bestIdx]
	// Remove item from queue (order-preserving slice delete)
	s.queue = append(s.queue[:bestIdx], s.queue[bestIdx+1:]...)
	s.lastCrawled[item.domain] = now

	return &crawlerv1.CrawlTarget{
		Url:        item.rawURL,
		Domain:     item.domain,
		Depth:      item.depth,
		ShouldWait: false,
	}, nil
}

func (s *Server) ReportResult(_ context.Context, res *crawlerv1.CrawlResult) (*crawlerv1.Ack, error) {
	s.mu.Lock()
	defer s.mu.Unlock()

	for _, raw := range res.DiscoveredUrls {
		u, err := url.Parse(raw)
		if err != nil || u.Scheme == "" || u.Host == "" {
			continue
		}
		if u.Scheme != "http" && u.Scheme != "https" {
			continue
		}
		// Keep the initial crawl scoped to the seed domain
		if s.allowedDomain != "" && !strings.EqualFold(u.Host, s.allowedDomain) {
			continue
		}
		s.enqueueLocked(raw, u.Host, 1)
	}

	return &crawlerv1.Ack{Ok: true}, nil
}

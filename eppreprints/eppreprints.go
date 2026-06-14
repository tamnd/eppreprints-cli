// Package eppreprints is the library behind the eppreprints command:
// the HTTP client, request shaping, and the typed data models for Europe PMC.
//
// The Client fetches papers from the Europe PMC REST API.
// No authentication is required. It sets a real User-Agent, paces requests
// so a busy session stays polite, and retries the transient failures
// (429 and 5xx) that any public API throws under load.
package eppreprints

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strings"
	"sync"
	"time"
)

// DefaultUserAgent identifies the client to Europe PMC.
const DefaultUserAgent = "Mozilla/5.0 (Macintosh; Intel Mac OS X 10_15_7) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/120.0.0.0 Safari/537.36"

// Config holds constructor parameters.
type Config struct {
	BaseURL   string
	UserAgent string
	Rate      time.Duration
	Retries   int
	Timeout   time.Duration
}

// DefaultConfig returns sensible defaults.
func DefaultConfig() Config {
	return Config{
		BaseURL:   "https://www.ebi.ac.uk/europepmc",
		UserAgent: DefaultUserAgent,
		Rate:      500 * time.Millisecond,
		Retries:   3,
		Timeout:   30 * time.Second,
	}
}

// Client talks to the Europe PMC REST API.
type Client struct {
	cfg        Config
	httpClient *http.Client
	mu         sync.Mutex
	last       time.Time
}

// NewClient returns a Client with the given config.
func NewClient(cfg Config) *Client {
	return &Client{
		cfg:        cfg,
		httpClient: &http.Client{Timeout: cfg.Timeout},
	}
}

// get performs a GET with pacing and retry logic.
func (c *Client) get(ctx context.Context, rawURL string) ([]byte, error) {
	var lastErr error
	for attempt := 0; attempt <= c.cfg.Retries; attempt++ {
		if attempt > 0 {
			select {
			case <-ctx.Done():
				return nil, ctx.Err()
			case <-time.After(backoff(attempt)):
			}
		}
		b, retry, err := c.do(ctx, rawURL)
		if err == nil {
			return b, nil
		}
		lastErr = err
		if !retry {
			return nil, err
		}
	}
	return nil, fmt.Errorf("get: %w", lastErr)
}

func (c *Client) do(ctx context.Context, rawURL string) ([]byte, bool, error) {
	c.pace()
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, rawURL, nil)
	if err != nil {
		return nil, false, err
	}
	req.Header.Set("User-Agent", c.cfg.UserAgent)

	resp, err := c.httpClient.Do(req)
	if err != nil {
		return nil, true, err
	}
	defer func() { _ = resp.Body.Close() }()

	if resp.StatusCode == http.StatusTooManyRequests || resp.StatusCode >= 500 {
		return nil, true, fmt.Errorf("http %d", resp.StatusCode)
	}
	if resp.StatusCode != http.StatusOK {
		return nil, false, fmt.Errorf("http %d", resp.StatusCode)
	}

	b, err := io.ReadAll(io.LimitReader(resp.Body, 8<<20))
	if err != nil {
		return nil, true, err
	}
	return b, false, nil
}

func (c *Client) pace() {
	c.mu.Lock()
	defer c.mu.Unlock()
	if c.cfg.Rate <= 0 {
		return
	}
	if wait := c.cfg.Rate - time.Since(c.last); wait > 0 {
		time.Sleep(wait)
	}
	c.last = time.Now()
}

func backoff(attempt int) time.Duration {
	d := time.Duration(attempt) * 500 * time.Millisecond
	if d > 5*time.Second {
		d = 5 * time.Second
	}
	return d
}

// Search searches for papers matching query, returning up to limit results.
func (c *Client) Search(ctx context.Context, query string, limit int) ([]Paper, error) {
	if limit <= 0 {
		limit = 20
	}
	pageSize := limit
	if pageSize > 1000 {
		pageSize = 1000
	}
	apiURL := fmt.Sprintf(
		"%s/webservices/rest/search?query=%s&resultType=lite&cursorMark=*&pageSize=%d&format=json",
		c.cfg.BaseURL, url.QueryEscape(query), pageSize,
	)
	raw, err := c.get(ctx, apiURL)
	if err != nil {
		return nil, err
	}
	var resp wireResponse
	if err := json.Unmarshal(raw, &resp); err != nil {
		return nil, fmt.Errorf("decode response: %w", err)
	}
	papers := make([]Paper, 0, len(resp.ResultList.Result))
	for i, w := range resp.ResultList.Result {
		if limit > 0 && i >= limit {
			break
		}
		papers = append(papers, wireToPaper(w, i+1))
	}
	return papers, nil
}

// Recent fetches recently published preprints.
func (c *Client) Recent(ctx context.Context, limit int) ([]Paper, error) {
	return c.Search(ctx, "has_preprint:y", limit)
}

func wireToPaper(w wirePaper, rank int) Paper {
	id := w.PMCID
	if id == "" {
		id = w.ID
	}
	source := w.Source
	if source == "" {
		source = "PMC"
	}
	paperURL := fmt.Sprintf("https://europepmc.org/article/%s/%s", strings.ToLower(source), id)
	authors := truncate(w.AuthorString, 80)
	pub := publishedYear(w.FirstPublicationDate)
	return Paper{
		Rank:      rank,
		Title:     w.Title,
		Authors:   authors,
		Journal:   w.JournalTitle,
		Published: pub,
		Cited:     w.CitedByCount,
		Open:      w.IsOpenAccess == "Y",
		ID:        id,
		URL:       paperURL,
	}
}

func publishedYear(date string) string {
	if len(date) >= 4 {
		return date[:4]
	}
	return date
}

func truncate(s string, n int) string {
	s = strings.TrimSpace(s)
	rs := []rune(s)
	if len(rs) <= n {
		return s
	}
	return string(rs[:n-1]) + "..."
}

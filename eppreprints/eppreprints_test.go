package eppreprints_test

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/tamnd/eppreprints-cli/eppreprints"
)

func papersPayload(papers []map[string]any) []byte {
	b, _ := json.Marshal(map[string]any{
		"hitCount":       len(papers),
		"nextCursorMark": "",
		"resultList":     map[string]any{"result": papers},
	})
	return b
}

func TestSearch(t *testing.T) {
	payload := papersPayload([]map[string]any{
		{
			"id":                   "PMC1234567",
			"source":               "PMC",
			"pmcid":                "PMC1234567",
			"title":                "Machine Learning in Healthcare",
			"authorString":         "Smith J, Jones A.",
			"journalTitle":         "Nature Medicine",
			"isOpenAccess":         "Y",
			"citedByCount":         42,
			"firstPublicationDate": "2023-06-15",
		},
	})

	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Header.Get("User-Agent") == "" {
			t.Error("request carried no User-Agent")
		}
		_, _ = w.Write(payload)
	}))
	defer srv.Close()

	cfg := eppreprints.DefaultConfig()
	cfg.BaseURL = srv.URL
	cfg.Rate = 0

	c := eppreprints.NewClient(cfg)
	papers, err := c.Search(context.Background(), "machine learning", 10)
	if err != nil {
		t.Fatal(err)
	}
	if len(papers) != 1 {
		t.Fatalf("got %d papers, want 1", len(papers))
	}
	if papers[0].Title != "Machine Learning in Healthcare" {
		t.Errorf("title = %q", papers[0].Title)
	}
	if papers[0].Rank != 1 {
		t.Errorf("rank = %d, want 1", papers[0].Rank)
	}
	if !papers[0].Open {
		t.Error("expected Open=true")
	}
	if papers[0].Published != "2023" {
		t.Errorf("published = %q, want 2023", papers[0].Published)
	}
}

func TestSearchLimit(t *testing.T) {
	items := make([]map[string]any, 5)
	for i := range items {
		items[i] = map[string]any{
			"id":                   "PMC123",
			"source":               "PMC",
			"pmcid":                "PMC123",
			"title":                "Test Paper",
			"authorString":         "Author A.",
			"journalTitle":         "Journal",
			"isOpenAccess":         "N",
			"citedByCount":         0,
			"firstPublicationDate": "2024-01-01",
		}
	}
	payload := papersPayload(items)

	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		_, _ = w.Write(payload)
	}))
	defer srv.Close()

	cfg := eppreprints.DefaultConfig()
	cfg.BaseURL = srv.URL
	cfg.Rate = 0

	c := eppreprints.NewClient(cfg)
	papers, err := c.Search(context.Background(), "test", 3)
	if err != nil {
		t.Fatal(err)
	}
	if len(papers) != 3 {
		t.Fatalf("got %d papers, want 3 (limit applied)", len(papers))
	}
}

func TestRecent(t *testing.T) {
	payload := papersPayload([]map[string]any{
		{
			"id":                   "PMC9999",
			"source":               "PMC",
			"pmcid":                "PMC9999",
			"title":                "Recent Preprint",
			"authorString":         "Author B.",
			"journalTitle":         "bioRxiv",
			"isOpenAccess":         "Y",
			"citedByCount":         0,
			"firstPublicationDate": "2026-06-01",
		},
	})

	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		_, _ = w.Write(payload)
	}))
	defer srv.Close()

	cfg := eppreprints.DefaultConfig()
	cfg.BaseURL = srv.URL
	cfg.Rate = 0

	c := eppreprints.NewClient(cfg)
	papers, err := c.Recent(context.Background(), 10)
	if err != nil {
		t.Fatal(err)
	}
	if len(papers) != 1 {
		t.Fatalf("got %d papers, want 1", len(papers))
	}
	if papers[0].Title != "Recent Preprint" {
		t.Errorf("title = %q", papers[0].Title)
	}
}

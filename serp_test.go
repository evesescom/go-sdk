package eveses

import (
	"context"
	"encoding/json"
	"io"
	"net/http"
	"testing"
)

func TestSerpSearch_BodyAndDecode(t *testing.T) {
	var gotPath, gotMethod string
	var gotBody map[string]any
	client, _ := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		gotPath, gotMethod = r.URL.Path, r.Method
		b, _ := io.ReadAll(r.Body)
		_ = json.Unmarshal(b, &gotBody)
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"id":"r1","type":"news","cached":true,"retail_micro_usd":1500,
			"results":[{"position":1,"title":"Example","url":"https://example.com/"}],
			"related_searches":["x"],"data":"top-level key must survive"}`))
	})

	num, no := 20, true
	res, err := client.Serp.Search(context.Background(), SerpSearchParams{
		Q: "best vpn", Type: "news", Country: "us", Num: &num, NoCache: &no,
	})
	if err != nil {
		t.Fatalf("Search: %v", err)
	}
	if gotMethod != http.MethodPost || gotPath != "/api/v1/serp/search" {
		t.Errorf("request = %s %s", gotMethod, gotPath)
	}
	if len(gotBody) != 5 || gotBody["q"] != "best vpn" || gotBody["type"] != "news" ||
		gotBody["country"] != "us" || gotBody["num"] != float64(20) || gotBody["no_cache"] != true {
		t.Errorf("body = %#v", gotBody)
	}
	if res.ID != "r1" || res.Type != "news" || !res.Cached || res.RetailMicroUSD != 1500 {
		t.Errorf("result = %#v", res)
	}
	if len(res.Results) != 1 || res.Results[0]["title"] != "Example" {
		t.Errorf("results = %#v", res.Results)
	}
	var raw map[string]any
	if err := json.Unmarshal(res.Raw, &raw); err != nil || raw["related_searches"] == nil || raw["data"] != "top-level key must survive" {
		t.Errorf("raw = %s (%v)", res.Raw, err)
	}
}

func TestSerpRates(t *testing.T) {
	client, _ := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet || r.URL.Path != "/api/v1/serp/rates" {
			t.Errorf("request = %s %s", r.Method, r.URL.Path)
		}
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"prices_micro_usd":{"search":1500,"news":1500,"images":1500,"places":3000},"large_page_units":2,"cache_seconds":3600}`))
	})
	r, err := client.Serp.Rates(context.Background())
	if err != nil {
		t.Fatalf("Rates: %v", err)
	}
	if r.PricesMicroUSD["places"] != 3000 || r.LargePageUnits != 2 || r.CacheSeconds != 3600 {
		t.Errorf("rates = %#v", r)
	}
}

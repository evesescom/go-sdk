package eveses

import (
	"context"
	"encoding/json"
)

const serpBase = "/api/v1/serp"

// SerpRates is the Search API price list returned by Serp.Rates. Prices are
// in micro-USD (1e-6 USD) per request, keyed by result type.
type SerpRates struct {
	PricesMicroUSD map[string]int `json:"prices_micro_usd"`
	LargePageUnits int            `json:"large_page_units"`
	CacheSeconds   int            `json:"cache_seconds"`
}

// SerpSearchParams are the options for Serp.Search. Q is required.
type SerpSearchParams struct {
	// Q is the query.
	Q string `json:"q"`
	// Type is search (default), news, images or places.
	Type string `json:"type,omitempty"`
	// Country is the ISO country the search is made from.
	Country string `json:"country,omitempty"`
	// Lang is the interface language.
	Lang string `json:"lang,omitempty"`
	// Location is a city or region, e.g. "Austin, Texas, United States".
	Location string `json:"location,omitempty"`
	// Num is results per page, 1 to 100 (default 10).
	Num *int `json:"num,omitempty"`
	// Page is the page number.
	Page *int `json:"page,omitempty"`
	// NoCache always asks live, never a cached answer.
	NoCache *bool `json:"no_cache,omitempty"`
}

// SerpResult is the response of Serp.Search. Results holds the entries for
// the requested type. Raw is the complete JSON body, for fields not typed
// here (answer box, knowledge graph, people also ask, related searches, ...).
type SerpResult struct {
	ID             string           `json:"id"`
	Type           string           `json:"type"`
	Cached         bool             `json:"cached"`
	RetailMicroUSD int              `json:"retail_micro_usd"`
	Results        []map[string]any `json:"results"`
	Raw            json.RawMessage  `json:"-"`
}

// SerpService wraps /api/v1/serp: live search results as JSON, billed per
// request from the wallet.
type SerpService struct {
	client *Client
}

// Rates returns the per-request prices for each result type.
func (s *SerpService) Rates(ctx context.Context) (*SerpRates, error) {
	var out SerpRates
	if err := s.client.do(ctx, requestOptions{method: "GET", path: serpBase + "/rates"}, &out); err != nil {
		return nil, err
	}
	return &out, nil
}

// Search runs a query. The response is a plain JSON object (no data
// envelope), so it is decoded as is.
func (s *SerpService) Search(ctx context.Context, params SerpSearchParams) (*SerpResult, error) {
	var raw json.RawMessage
	if err := s.client.do(ctx, requestOptions{method: "POST", path: serpBase + "/search", body: params}, &raw); err != nil {
		return nil, err
	}
	var out SerpResult
	if err := json.Unmarshal(raw, &out); err != nil {
		return nil, &Error{Message: "decode response: " + err.Error()}
	}
	out.Raw = raw
	if out.Results == nil {
		out.Results = []map[string]any{}
	}
	return &out, nil
}

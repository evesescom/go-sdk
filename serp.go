package eveses

import (
	"context"
	"encoding/json"
	"net/url"
	"strconv"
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

// SerpUsageItem is one billed search. The query text is not stored, so it is
// not listed.
type SerpUsageItem struct {
	ID           string `json:"id"`
	Type         string `json:"type"`
	Units        int    `json:"units"`
	Cached       bool   `json:"cached"`
	CostMicroUSD int    `json:"cost_micro_usd"`
	CreatedAt    string `json:"created_at,omitempty"`
}

// SerpUsageTotals is the request count and spend for a period.
type SerpUsageTotals struct {
	Requests     int `json:"requests"`
	CostMicroUSD int `json:"cost_micro_usd"`
}

// SerpUsageResponse is the response of Serp.Usage.
type SerpUsageResponse struct {
	Data    []SerpUsageItem `json:"data"`
	Summary struct {
		Today      SerpUsageTotals `json:"today"`
		Last30Days SerpUsageTotals `json:"last_30_days"`
	} `json:"summary"`
	Meta struct {
		NextCursor       string `json:"next_cursor,omitempty"`
		HasMore          bool   `json:"has_more"`
		UnbilledMicroUSD int    `json:"unbilled_micro_usd"`
	} `json:"meta"`
}

// SerpUsageParams are the optional filters for Serp.Usage.
type SerpUsageParams struct {
	Type   string
	Cursor string
	Limit  int
}

// Usage returns billed searches, newest first, with request counts and spend
// for today and the last 30 days. params may be nil.
func (s *SerpService) Usage(ctx context.Context, params *SerpUsageParams) (*SerpUsageResponse, error) {
	q := url.Values{}
	if params != nil {
		if params.Type != "" {
			q.Set("type", params.Type)
		}
		if params.Cursor != "" {
			q.Set("cursor", params.Cursor)
		}
		if params.Limit > 0 {
			q.Set("limit", strconv.Itoa(params.Limit))
		}
	}
	var out SerpUsageResponse
	if err := s.client.do(ctx, requestOptions{method: "GET", path: serpBase + "/usage", query: q}, &out); err != nil {
		return nil, err
	}
	if out.Data == nil {
		out.Data = []SerpUsageItem{}
	}
	return &out, nil
}

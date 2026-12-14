package eveses

import (
	"context"
	"net/url"
)

const browserPath = "/api/v1/browser"

// BrowserRates is the cloud browser price list and limits returned by
// Browser.Rates. Prices are in micro-USD (1e-6 USD).
type BrowserRates struct {
	PriceMicroUSDPerMinute   int  `json:"price_micro_usd_per_minute"`
	CaptchaMicroUSDPerMinute int  `json:"captcha_micro_usd_per_minute"`
	ProxyMicroUSDPerMB       int  `json:"proxy_micro_usd_per_mb"`
	MaxMinutes               int  `json:"max_minutes"`
	MaxConcurrent            int  `json:"max_concurrent"`
	OwnProxy                 bool `json:"own_proxy"`
	Profiles                 bool `json:"profiles"`
	Recording                bool `json:"recording"`
	ProxySwitch              bool `json:"proxy_switch"`
}

// BrowserSession is a cloud browser session. WebsocketURL and LiveViewURL are
// only present on the response of Browser.Start. Nullable fields are pointers.
type BrowserSession struct {
	ID             string   `json:"id"`
	Status         string   `json:"status"`
	WebsocketURL   string   `json:"websocket_url,omitempty"`
	LiveViewURL    string   `json:"live_view_url,omitempty"`
	ExpiresAt      string   `json:"expires_at,omitempty"`
	StartedAt      string   `json:"started_at,omitempty"`
	ReleasedAt     string   `json:"released_at,omitempty"`
	MinutesBilled  *int     `json:"minutes_billed,omitempty"`
	ProxyMB        *float64 `json:"proxy_mb,omitempty"`
	ProxyLimitMB   *int     `json:"proxy_limit_mb,omitempty"`
	RetailMicroUSD *int     `json:"retail_micro_usd,omitempty"`
	Record         bool     `json:"record"`
}

// BrowserStartParams are the options for Browser.Start. Only the fields you
// set are sent. Width and Height must be given together.
type BrowserStartParams struct {
	// Minutes is the longest the session may run (1 to MaxMinutes, default 10).
	Minutes *int `json:"minutes,omitempty"`
	// UseProxy routes through the residential proxy, billed per MB.
	UseProxy *bool `json:"use_proxy,omitempty"`
	// ProxyCountry is the two-letter exit country (default us).
	ProxyCountry string `json:"proxy_country,omitempty"`
	// ProxyMBLimit caps proxy traffic for the session, in MB.
	ProxyMBLimit *int `json:"proxy_mb_limit,omitempty"`
	// ProxyURL is your own proxy (http, https or socks5), where Rates shows OwnProxy.
	ProxyURL string `json:"proxy_url,omitempty"`
	// SolveCaptcha solves CAPTCHAs automatically.
	SolveCaptcha *bool `json:"solve_captcha,omitempty"`
	// BlockAds blocks ads and trackers.
	BlockAds *bool `json:"block_ads,omitempty"`
	// ProfileID loads a saved profile (see Browser.CreateProfile).
	ProfileID string `json:"profile_id,omitempty"`
	// Record records the session as a video, fetched with Browser.Recording.
	Record *bool `json:"record,omitempty"`
	// Width and Height set the window size (give both).
	Width  *int `json:"width,omitempty"`
	Height *int `json:"height,omitempty"`
}

// BrowserProxyParams are the options for Browser.SetProxy. Only the fields you
// set are sent.
type BrowserProxyParams struct {
	// Country is the two-letter exit country.
	Country string `json:"country,omitempty"`
	// Rotate asks for a fresh exit IP.
	Rotate *bool `json:"rotate,omitempty"`
	// Off goes direct, without a proxy.
	Off *bool `json:"off,omitempty"`
	// ProxyMBLimit raises the session's proxy traffic cap, in MB.
	ProxyMBLimit *int `json:"proxy_mb_limit,omitempty"`
}

// BrowserProxyState is the proxy state returned by Browser.SetProxy.
type BrowserProxyState struct {
	Country      string `json:"country,omitempty"`
	ExitIP       string `json:"exit_ip,omitempty"`
	ProxyLimitMB *int   `json:"proxy_limit_mb,omitempty"`
}

// BrowserProfile is a saved browser profile that keeps logins, cookies and
// local storage between sessions.
type BrowserProfile struct {
	ID         string `json:"id"`
	Name       string `json:"name"`
	LastUsedAt string `json:"last_used_at,omitempty"`
	CreatedAt  string `json:"created_at,omitempty"`
}

// BrowserService wraps /api/v1/browser: a real Chrome in the cloud. Start one,
// connect any CDP client (Playwright, Puppeteer, chromedp) to WebsocketURL,
// release it when done. Billed per started minute plus proxy traffic.
type BrowserService struct {
	client *Client
}

// Rates returns the cloud browser prices and limits.
func (s *BrowserService) Rates(ctx context.Context) (*BrowserRates, error) {
	var out BrowserRates
	if err := s.client.do(ctx, requestOptions{method: "GET", path: browserPath + "/rates"}, &out); err != nil {
		return nil, err
	}
	return &out, nil
}

// Start launches a browser. A nil params starts one with the defaults.
func (s *BrowserService) Start(ctx context.Context, params *BrowserStartParams) (*BrowserSession, error) {
	var body any = map[string]any{}
	if params != nil {
		body = params
	}
	var out BrowserSession
	if err := s.client.do(ctx, requestOptions{method: "POST", path: browserPath + "/sessions", body: body}, &out); err != nil {
		return nil, err
	}
	return &out, nil
}

// List returns your browsers, newest first (up to 100).
func (s *BrowserService) List(ctx context.Context) ([]BrowserSession, error) {
	var out struct {
		Sessions []BrowserSession `json:"sessions"`
	}
	if err := s.client.do(ctx, requestOptions{method: "GET", path: browserPath + "/sessions"}, &out); err != nil {
		return nil, err
	}
	if out.Sessions == nil {
		out.Sessions = []BrowserSession{}
	}
	return out.Sessions, nil
}

// Release stops a browser now and bills the minutes used. Releasing twice is
// harmless.
func (s *BrowserService) Release(ctx context.Context, id string) (*BrowserSession, error) {
	var out BrowserSession
	if err := s.client.do(ctx, requestOptions{
		method: "POST",
		path:   browserPath + "/sessions/" + url.PathEscape(id) + "/release",
	}, &out); err != nil {
		return nil, err
	}
	return &out, nil
}

// SetProxy changes a running browser's proxy (country, fresh IP, or off)
// without restarting it. A nil params sends an empty body.
func (s *BrowserService) SetProxy(ctx context.Context, id string, params *BrowserProxyParams) (*BrowserProxyState, error) {
	var body any = map[string]any{}
	if params != nil {
		body = params
	}
	var out BrowserProxyState
	if err := s.client.do(ctx, requestOptions{
		method: "POST",
		path:   browserPath + "/sessions/" + url.PathEscape(id) + "/proxy",
		body:   body,
	}, &out); err != nil {
		return nil, err
	}
	return &out, nil
}

// Recording downloads the MP4 video of a session started with Record. It is
// ready shortly after the session ends; until then the API answers 404.
func (s *BrowserService) Recording(ctx context.Context, id string) ([]byte, error) {
	var out []byte
	if err := s.client.do(ctx, requestOptions{
		method:  "GET",
		path:    browserPath + "/sessions/" + url.PathEscape(id) + "/recording",
		headers: map[string]string{"Accept": "video/mp4"},
	}, &out); err != nil {
		return nil, err
	}
	return out, nil
}

// Profiles lists your saved browser profiles.
func (s *BrowserService) Profiles(ctx context.Context) ([]BrowserProfile, error) {
	var out struct {
		Profiles []BrowserProfile `json:"profiles"`
	}
	if err := s.client.do(ctx, requestOptions{method: "GET", path: browserPath + "/profiles"}, &out); err != nil {
		return nil, err
	}
	if out.Profiles == nil {
		out.Profiles = []BrowserProfile{}
	}
	return out.Profiles, nil
}

// CreateProfile creates a named profile. Pass its ID as BrowserStartParams.ProfileID.
func (s *BrowserService) CreateProfile(ctx context.Context, name string) (*BrowserProfile, error) {
	var out BrowserProfile
	if err := s.client.do(ctx, requestOptions{
		method: "POST",
		path:   browserPath + "/profiles",
		body:   map[string]any{"name": name},
	}, &out); err != nil {
		return nil, err
	}
	return &out, nil
}

// DeleteProfile deletes a profile for good. Fails with 409 while a running
// browser uses it.
func (s *BrowserService) DeleteProfile(ctx context.Context, id string) error {
	return s.client.do(ctx, requestOptions{
		method: "DELETE",
		path:   browserPath + "/profiles/" + url.PathEscape(id),
	}, nil)
}

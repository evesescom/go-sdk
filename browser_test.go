package eveses

import (
	"bytes"
	"context"
	"encoding/json"
	"io"
	"net/http"
	"testing"
)

func TestBrowserStart_SendsOnlySetParams(t *testing.T) {
	var gotPath, gotMethod string
	var gotBody map[string]any

	client, _ := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		gotPath, gotMethod = r.URL.Path, r.Method
		body, _ := io.ReadAll(r.Body)
		_ = json.Unmarshal(body, &gotBody)
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusCreated)
		_, _ = w.Write([]byte(`{"id":"s1","status":"live","websocket_url":"wss://x/ws","live_view_url":"https://x/v","expires_at":"2026-12-13T12:15:00+00:00","record":true}`))
	})

	yes, mins := true, 5
	sess, err := client.Browser.Start(context.Background(), &BrowserStartParams{
		Minutes: &mins, UseProxy: &yes, ProxyCountry: "de", Record: &yes,
	})
	if err != nil {
		t.Fatalf("Start: %v", err)
	}
	if gotMethod != http.MethodPost || gotPath != "/api/v1/browser/sessions" {
		t.Errorf("request = %s %s", gotMethod, gotPath)
	}
	if len(gotBody) != 4 || gotBody["minutes"] != float64(5) || gotBody["use_proxy"] != true ||
		gotBody["proxy_country"] != "de" || gotBody["record"] != true {
		t.Errorf("body = %#v", gotBody)
	}
	if sess.ID != "s1" || sess.WebsocketURL != "wss://x/ws" || sess.LiveViewURL != "https://x/v" || !sess.Record {
		t.Errorf("session = %#v", sess)
	}
}

func TestBrowserStart_NilParamsSendsEmptyObject(t *testing.T) {
	var gotBody string
	client, _ := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		b, _ := io.ReadAll(r.Body)
		gotBody = string(b)
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"id":"s1","status":"live"}`))
	})
	if _, err := client.Browser.Start(context.Background(), nil); err != nil {
		t.Fatalf("Start: %v", err)
	}
	if gotBody != "{}" {
		t.Errorf("body = %q", gotBody)
	}
}

func TestBrowserList_UnwrapsSessions(t *testing.T) {
	client, _ := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet || r.URL.Path != "/api/v1/browser/sessions" {
			t.Errorf("request = %s %s", r.Method, r.URL.Path)
		}
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"sessions":[{"id":"a","status":"released","minutes_billed":3,"proxy_mb":1.5,"proxy_limit_mb":100,"retail_micro_usd":4200,"record":false,"released_at":null}]}`))
	})
	list, err := client.Browser.List(context.Background())
	if err != nil {
		t.Fatalf("List: %v", err)
	}
	if len(list) != 1 || list[0].ID != "a" {
		t.Fatalf("list = %#v", list)
	}
	s := list[0]
	if s.MinutesBilled == nil || *s.MinutesBilled != 3 || s.ProxyMB == nil || *s.ProxyMB != 1.5 ||
		s.RetailMicroUSD == nil || *s.RetailMicroUSD != 4200 || s.ProxyLimitMB == nil || *s.ProxyLimitMB != 100 {
		t.Errorf("typed fields = %#v", s)
	}
}

func TestBrowserRates(t *testing.T) {
	client, _ := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/api/v1/browser/rates" {
			t.Errorf("path = %s", r.URL.Path)
		}
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"price_micro_usd_per_minute":1400,"captcha_micro_usd_per_minute":0,"proxy_micro_usd_per_mb":7000,"max_minutes":240,"max_concurrent":3,"own_proxy":false,"profiles":true,"recording":true,"proxy_switch":true}`))
	})
	r, err := client.Browser.Rates(context.Background())
	if err != nil {
		t.Fatalf("Rates: %v", err)
	}
	if r.PriceMicroUSDPerMinute != 1400 || r.MaxConcurrent != 3 || r.OwnProxy || !r.Recording {
		t.Errorf("rates = %#v", r)
	}
}

func TestBrowserRelease_EscapesID(t *testing.T) {
	var gotPath, gotMethod string
	client, _ := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		gotPath, gotMethod = r.URL.EscapedPath(), r.Method
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"id":"a/b","status":"released","minutes_billed":3}`))
	})
	s, err := client.Browser.Release(context.Background(), "a/b")
	if err != nil {
		t.Fatalf("Release: %v", err)
	}
	if gotMethod != http.MethodPost || gotPath != "/api/v1/browser/sessions/a%2Fb/release" {
		t.Errorf("request = %s %s", gotMethod, gotPath)
	}
	if s.Status != "released" {
		t.Errorf("session = %#v", s)
	}
}

func TestBrowserSetProxy(t *testing.T) {
	var gotPath string
	var gotBody map[string]any
	client, _ := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		gotPath = r.URL.Path
		b, _ := io.ReadAll(r.Body)
		_ = json.Unmarshal(b, &gotBody)
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"country":"fr","exit_ip":"203.0.113.7","proxy_limit_mb":500}`))
	})
	yes := true
	st, err := client.Browser.SetProxy(context.Background(), "s1", &BrowserProxyParams{Country: "fr", Rotate: &yes})
	if err != nil {
		t.Fatalf("SetProxy: %v", err)
	}
	if gotPath != "/api/v1/browser/sessions/s1/proxy" {
		t.Errorf("path = %s", gotPath)
	}
	if len(gotBody) != 2 || gotBody["country"] != "fr" || gotBody["rotate"] != true {
		t.Errorf("body = %#v", gotBody)
	}
	if st.Country != "fr" || st.ExitIP != "203.0.113.7" || st.ProxyLimitMB == nil || *st.ProxyLimitMB != 500 {
		t.Errorf("state = %#v", st)
	}
}

func TestBrowserRecording_RawBytes(t *testing.T) {
	video := []byte{0x00, 0x00, 0x00, 0x18, 'f', 't', 'y', 'p', 0xff, 0xfe, 0x00}
	client, _ := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/api/v1/browser/sessions/s1/recording" {
			t.Errorf("path = %s", r.URL.Path)
		}
		w.Header().Set("Content-Type", "video/mp4")
		_, _ = w.Write(video)
	})
	got, err := client.Browser.Recording(context.Background(), "s1")
	if err != nil {
		t.Fatalf("Recording: %v", err)
	}
	if !bytes.Equal(got, video) {
		t.Errorf("bytes = %v", got)
	}
}

func TestBrowserRecording_NotReady404(t *testing.T) {
	client, _ := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusNotFound)
		_, _ = w.Write([]byte(`{"message":"No recording for this session yet"}`))
	})
	_, err := client.Browser.Recording(context.Background(), "s1")
	e, ok := err.(*Error)
	if !ok || e.StatusCode != 404 {
		t.Fatalf("err = %#v", err)
	}
}

func TestBrowserProfiles_CRUD(t *testing.T) {
	var calls []string
	client, _ := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		calls = append(calls, r.Method+" "+r.URL.Path)
		w.Header().Set("Content-Type", "application/json")
		switch r.Method {
		case http.MethodGet:
			_, _ = w.Write([]byte(`{"profiles":[{"id":"p1","name":"shop","last_used_at":null,"created_at":"2026-12-12T10:00:00+00:00"}]}`))
		case http.MethodPost:
			b, _ := io.ReadAll(r.Body)
			var body map[string]any
			_ = json.Unmarshal(b, &body)
			if body["name"] != "shop" {
				t.Errorf("body = %#v", body)
			}
			w.WriteHeader(http.StatusCreated)
			_, _ = w.Write([]byte(`{"id":"p1","name":"shop","created_at":"2026-12-12T10:00:00+00:00"}`))
		case http.MethodDelete:
			_, _ = w.Write([]byte(`{"deleted":true}`))
		}
	})
	ctx := context.Background()

	list, err := client.Browser.Profiles(ctx)
	if err != nil || len(list) != 1 || list[0].ID != "p1" || list[0].Name != "shop" {
		t.Fatalf("Profiles = %#v, %v", list, err)
	}
	p, err := client.Browser.CreateProfile(ctx, "shop")
	if err != nil || p.ID != "p1" {
		t.Fatalf("CreateProfile = %#v, %v", p, err)
	}
	if err := client.Browser.DeleteProfile(ctx, "p1"); err != nil {
		t.Fatalf("DeleteProfile: %v", err)
	}
	want := []string{"GET /api/v1/browser/profiles", "POST /api/v1/browser/profiles", "DELETE /api/v1/browser/profiles/p1"}
	if len(calls) != 3 || calls[0] != want[0] || calls[1] != want[1] || calls[2] != want[2] {
		t.Errorf("calls = %v", calls)
	}
}

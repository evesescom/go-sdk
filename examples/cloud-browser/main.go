// cloud-browser — drive a cloud Chrome with chromedp.
//
// This example has its own go.mod so chromedp stays out of the SDK module.
//
// Run me
// ------
//
//	cd sdk/go/examples/cloud-browser
//	export EVESES_API_KEY=sk_live_xxx
//	go run .
//
// What it does
// ------------
//
//  1. Starts a browser with the residential proxy (exit country de) and
//     recording on.
//  2. Connects chromedp to its websocket_url, opens a page, prints the title.
//  3. Releases the browser (deferred), then downloads the recording to
//     recording.mp4, retrying while the video is not ready yet (404).
//  4. Profiles: creates one, starts a browser with it, deletes it.
//
// Browsers are billed per started minute plus proxy traffic.
package main

import (
	"context"
	"errors"
	"fmt"
	"log"
	"os"
	"time"

	"github.com/chromedp/chromedp"
	"github.com/chromedp/chromedp/remote"
	eveses "github.com/evesescom/go-sdk"
)

func main() {
	client, err := eveses.New(eveses.Config{APIKey: os.Getenv("EVESES_API_KEY")})
	if err != nil {
		log.Fatalf("construct client: %v", err)
	}
	ctx := context.Background()

	id := run(ctx, client)

	// The video is ready shortly after the session ends.
	data, err := recordingWithRetry(ctx, client, id)
	if err != nil {
		log.Fatalf("recording: %v", err)
	}
	if err := os.WriteFile("recording.mp4", data, 0o644); err != nil {
		log.Fatalf("write recording: %v", err)
	}
	fmt.Printf("saved recording.mp4 (%d bytes)\n", len(data))

	profileDemo(ctx, client)
}

// run starts a browser, opens a page and returns the session id. The browser
// is released when run returns.
func run(ctx context.Context, client *eveses.Client) string {
	yes := true
	sess, err := client.Browser.Start(ctx, &eveses.BrowserStartParams{
		UseProxy:     &yes,
		ProxyCountry: "de",
		Record:       &yes,
	})
	if err != nil {
		log.Fatalf("start browser: %v", err)
	}
	defer func() {
		done, err := client.Browser.Release(ctx, sess.ID)
		if err != nil {
			log.Printf("release: %v", err)
			return
		}
		fmt.Println("released, status:", done.Status)
	}()
	fmt.Println("session:", sess.ID, "live view:", sess.LiveViewURL)

	// A websocket URL with its own path or query is used as it is.
	allocCtx, cancelAlloc := remote.NewAllocator(ctx, sess.WebsocketURL)
	defer cancelAlloc()
	taskCtx, cancelTask := chromedp.NewContext(allocCtx)
	defer cancelTask()

	if err := chromedp.Do(taskCtx, chromedp.Navigate("https://example.com")); err != nil {
		log.Printf("navigate: %v", err)
	} else if title, err := chromedp.Run(taskCtx, chromedp.Title()); err != nil {
		log.Printf("title: %v", err)
	} else {
		fmt.Println("title:", title)
	}
	return sess.ID
}

func recordingWithRetry(ctx context.Context, client *eveses.Client, id string) ([]byte, error) {
	var lastErr error
	for attempt := 0; attempt < 6; attempt++ {
		data, err := client.Browser.Recording(ctx, id)
		if err == nil {
			return data, nil
		}
		var apiErr *eveses.Error
		if !errors.As(err, &apiErr) || apiErr.StatusCode != 404 {
			return nil, err
		}
		lastErr = err
		time.Sleep(5 * time.Second)
	}
	return nil, lastErr
}

func profileDemo(ctx context.Context, client *eveses.Client) {
	profile, err := client.Browser.CreateProfile(ctx, "example profile")
	if err != nil {
		log.Fatalf("create profile: %v", err)
	}
	fmt.Println("profile:", profile.ID)

	sess, err := client.Browser.Start(ctx, &eveses.BrowserStartParams{ProfileID: profile.ID})
	if err != nil {
		log.Fatalf("start with profile: %v", err)
	}
	// Logins and cookies made in this browser are kept in the profile.
	if _, err := client.Browser.Release(ctx, sess.ID); err != nil {
		log.Printf("release: %v", err)
	}

	// A profile in use by a running browser cannot be deleted (409).
	if err := client.Browser.DeleteProfile(ctx, profile.ID); err != nil {
		log.Fatalf("delete profile: %v", err)
	}
	fmt.Println("profile deleted")
}

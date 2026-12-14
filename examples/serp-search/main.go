// serp-search — live search results as JSON.
//
// Run me
// ------
//
//	cd sdk/go
//	export EVESES_API_KEY=sk_live_xxx
//	go run ./examples/serp-search
//
// What it does
// ------------
//
//  1. Prints the per-request prices.
//  2. Runs a search and prints the top results.
//
// Each request is billed from the wallet; a request that fails upstream is
// not charged.
package main

import (
	"context"
	"fmt"
	"log"
	"os"

	eveses "github.com/evesescom/go-sdk"
)

func main() {
	client, err := eveses.New(eveses.Config{APIKey: os.Getenv("EVESES_API_KEY")})
	if err != nil {
		log.Fatalf("construct client: %v", err)
	}
	ctx := context.Background()

	rates, err := client.Serp.Rates(ctx)
	if err != nil {
		log.Fatalf("rates: %v", err)
	}
	fmt.Println("prices (micro-USD):", rates.PricesMicroUSD)

	num := 5
	res, err := client.Serp.Search(ctx, eveses.SerpSearchParams{
		Q:       "best vpn for travel",
		Country: "us",
		Lang:    "en",
		Num:     &num,
	})
	if err != nil {
		log.Fatalf("search: %v", err)
	}
	fmt.Printf("%s cached=%v cost=%d\n", res.ID, res.Cached, res.RetailMicroUSD)
	for _, r := range res.Results {
		fmt.Printf("%v. %v\n   %v\n", r["position"], r["title"], r["url"])
	}
}

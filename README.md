# Eveses Go SDK

Official Go SDK for the [Eveses](https://eveses.com) API. Idiomatic, context-first, stdlib-only.

> Module path is a placeholder — adjust `go.mod` and your `go get` URL to wherever you publish.

## Install

```bash
go get github.com/evesescom/go-sdk
```

Requires Go 1.21+. No external dependencies.

## Quickstart

```go
client, _ := eveses.New(eveses.Config{APIKey: os.Getenv("EVESES_API_KEY")})
order, _ := client.Numbers.Create(ctx, &eveses.CreateNumberParams{Country: "ua", Service: "telegram"})
sms, _   := client.Numbers.Sms(ctx, order.OrderID)
bal, _   := client.Wallet.Balance(ctx)
prods, _ := client.Numbers.Products(ctx, &eveses.NumbersProductsParams{Mode: eveses.OrderModeActivation, Country: "ua"})
```

> **v0.4.0 note:** all request paths moved to `/api/v1/*`. The old `Activations`
> + `Catalog` modules are now the single `Numbers` module; `Proxy.Purchase` /
> `WebUnblocker.Purchase` / `Emails.Purchase` are now `Buy`; and the
> `Fingerprints` module has been removed. See the [changelog](#040).

`EVESES_API_KEY` should be a Sanctum API token (kind=`api_key`) issued from your Eveses dashboard. Never commit it — read it from the environment, a secret manager, or your platform's config store.

## Numbers

The merged number-ordering (activations + rent) and catalog module — hits
`/api/v1/numbers/*`.

```go
import "context"

ctx := context.Background()
order, err := client.Numbers.Create(ctx, &eveses.CreateNumberParams{
    Country:        "ua",
    Service:        "telegram",
    IdempotencyKey: "abc-123", // sent as Idempotency-Key header
})

// Poll for SMS
bundle, _ := client.Numbers.Sms(ctx, order.OrderID)
for _, m := range bundle.Stored { fmt.Println(m.Text) }
for _, m := range bundle.Fresh  { fmt.Println(m.Text) }

// Order actions
_, _ = client.Numbers.Finish(ctx, order.OrderID)
_, _ = client.Numbers.Cancel(ctx, order.OrderID)
_, _ = client.Numbers.Retry(ctx, order.OrderID)
_, _ = client.Numbers.Repeat(ctx, order.OrderID)
_, _ = client.Numbers.AutoRenew(ctx, order.OrderID, true) // rent orders
again, _ := client.Numbers.Get(ctx, order.OrderID)
_ = again

// Buy several at once
orders, _ := client.Numbers.CreateBatch(ctx, []*eveses.CreateNumberParams{
    {Country: "ua", Service: "telegram"},
    {Country: "pl", Service: "wa"},
})
_ = orders

// Catalog reads
countries, _ := client.Numbers.Countries(ctx, &eveses.NumbersCountriesParams{Mode: eveses.OrderModeActivation})
products,  _ := client.Numbers.Products(ctx,  &eveses.NumbersProductsParams{Mode: eveses.OrderModeActivation, Country: "ua"})
carriers,  _ := client.Numbers.Carriers(ctx, "ua", eveses.OrderModeActivation)
summary,   _ := client.Numbers.Summary(ctx) // aggregate counts across your orders
states,    _ := client.Numbers.States(ctx, "us", eveses.OrderModeActivation)
_, _, _, _, _ = countries, products, carriers, summary, states

dur := 60
pricing, _ := client.Numbers.Pricing(ctx, &eveses.NumbersPricingParams{
    Country:         "ua",
    Service:         "telegram",
    Mode:            eveses.OrderModeRent,
    DurationMinutes: &dur,
})
_ = pricing
```

The `Service` field on `NumbersPricingParams` is the friendlier name for the wire param `product`; the SDK translates it for you. Same for `DurationMinutes` → `duration`.

## Wallet

```go
bal, err := client.Wallet.Balance(ctx)
fmt.Println(bal.AvailableBalance, bal.Currency) // e.g. 4800 USD (cents)
```

## Proxy

Residential (metered, per-GB) and static (per-IP: ISP, datacenter, IPv6, sneaker, mobile) proxies. Read the catalogue, browse targeting (`Locations`, and `LocationsDetail` for a per-country state/city/ISP picker), quote, buy, list, extend, auto-renew, reset sessions, view usage, and manage the residential subscription.

All paths hit `/api/v1/proxy/*` (singular). Orders live under `/orders`.

```go
// Pricing / connection info
prices, _ := client.Proxy.Pricing(ctx)                                  // residential GB ladder + static catalogue
eps, _    := client.Proxy.Endpoints(ctx)                                // white-label entry subdomains + ports
locs, _   := client.Proxy.Locations(ctx, eveses.ProxyTypeResidential)   // targeting
quotas, _ := client.Proxy.Quotas(ctx)                                   // remaining prepaid GB

// Drill into one country for its state / city / ISP picker
detail, _ := client.Proxy.LocationsDetail(ctx, "us", eveses.ProxyTypeResidential)
_ = detail

// Quote + buy residential GB
q, _ := client.Proxy.Quote(ctx, &eveses.ProxyQuoteParams{Type: eveses.ProxyTypeResidential, GB: 5})
order, _ := client.Proxy.Buy(ctx, &eveses.ProxyPurchaseParams{
    Type: eveses.ProxyTypeResidential, GB: 5, IdempotencyKey: "abc-123",
})

// Or buy static IPs via a product/plan/location selection
_, _ = client.Proxy.Buy(ctx, &eveses.ProxyPurchaseParams{
    Type:      eveses.ProxyTypeISP,
    Selection: &eveses.ProxyStaticSelection{ProductID: 1, PlanID: 2, LocationID: 3, Quantity: 2},
})

list, _ := client.Proxy.List(ctx)                      // GET /orders — residential + subscription + per-IP orders
one, _  := client.Proxy.Get(ctx, order.UUID)           // GET /orders/{uuid}
_ = one
_, _ = client.Proxy.Extend(ctx, order.UUID, 30)        // POST /orders/{uuid}/extend
_, _ = client.Proxy.AutoRenew(ctx, order.UUID, true)   // POST /orders/{uuid}/auto-renew
_ = client.Proxy.ResetSessions(ctx)                    // rotate residential sticky sessions
usage, _ := client.Proxy.Usage(ctx, "2026-06-01", "2026-06-30")
_, _ = client.Proxy.Trial(ctx)                         // one-time free trial

// Residential subscription lifecycle
_, _ = client.Proxy.SubscriptionCancel(ctx)
_, _ = client.Proxy.SubscriptionPause(ctx)
_, _ = client.Proxy.SubscriptionResume(ctx)
```

## Marketplace

Browse and buy from the account marketplace — digital goods (e.g. accounts)
delivered as a revealable secret payload. Read/browse routes are public
(`/api/public/marketplace/*`); quote, buy, and order management are
authenticated (`/api/v1/marketplace/*`).

The catalog **never exposes the upstream provider**. Attributes are normalized
so you filter/group on stable values:

- `country` — ISO-2 uppercase (`US`, `DE`) or a region slug (`mix`, `cis`, `eu`, `asia`, `africa`, `latam`)
- `origin` — `autoreg` | `selfreg` | `real` | `retrieve`
- `format` — `tdata` | `session_json` | `session`
- `twofa` — bool

### Browse

```go
cats, _    := client.Marketplace.Categories(ctx)          // available categories
filters, _ := client.Marketplace.Filters(ctx, "accounts") // facets for a category
_, _ = cats, filters
```

### Catalog + GroupBy

`GroupBy` controls the shape of `Catalog`'s response:

- `"country"` (or omitted) — a plain list under `items`: one entry per SKU.
- `"attributes"` — same-type products collapse into `groups`; each group carries
  a `prices_cents` variant ladder plus a `has_attributes` flag telling you
  whether a further attribute pick (format/twofa/…) narrows the group to a SKU.

```go
// Attributes-grouped: groups with prices_cents + has_attributes
catalog, _ := client.Marketplace.Catalog(ctx, &eveses.MarketplaceCatalogParams{
    Category: "accounts",
    Country:  "US",
    Origin:   "autoreg",
    GroupBy:  "attributes",
})
_ = catalog

// Plain (per-SKU) listing — items, not groups
flat, _ := client.Marketplace.Catalog(ctx, &eveses.MarketplaceCatalogParams{
    Category: "accounts",
    Country:  "US",
    GroupBy:  "country",
})
_ = flat
```

`Twofa` is a `*bool`, so leave it nil to skip the filter or set it explicitly:

```go
yes := true
twofaOnly, _ := client.Marketplace.Catalog(ctx, &eveses.MarketplaceCatalogParams{
    Category: "accounts", Format: "session_json", Twofa: &yes,
})
_ = twofaOnly
```

### Purchase flow

```go
// Quote a specific category/sku before committing
q, _ := client.Marketplace.Quote(ctx, "accounts", "some-sku")
_ = q

order, _ := client.Marketplace.Buy(ctx, &eveses.MarketplaceBuyParams{
    Category:       "accounts",
    SKU:            "some-sku",
    Quantity:       1,
    Inputs:         map[string]any{}, // optional SKU-specific purchase inputs
    IdempotencyKey: "abc-123",        // sent as the Idempotency-Key header
})

// List your orders, fetch one, then reveal the delivered secret payload
orders, _ := client.Marketplace.Orders(ctx)
one, _    := client.Marketplace.Order(ctx, order["uuid"].(string))
secret, _ := client.Marketplace.Reveal(ctx, order["uuid"].(string))
_, _, _ = orders, one, secret
```

Browse/order responses are returned as `map[string]any` — the marketplace
payload varies by category, so the SDK hands you the decoded JSON object.

## WebUnblocker

Request-metered Web Unblocker access — hits `/api/v1/webunblocker/*` (no
hyphen). Pricing, quoting, buying, listing, trial, access/quota checks, and
subscription lifecycle.

```go
prices, _ := client.WebUnblocker.Pricing(ctx)
q, _    := client.WebUnblocker.Quote(ctx, 10000, false)              // requests, subscription
order, _ := client.WebUnblocker.Buy(ctx, 10000, false, "abc-123")    // requests, subscription, idempotencyKey — POST /orders
orders, _ := client.WebUnblocker.List(ctx)                           // GET /orders
_, _ = orders, prices
_, _ = client.WebUnblocker.Trial(ctx)                                // one-time free trial

access, _ := client.WebUnblocker.Access(ctx)                         // credentials + quota + orders
fmt.Println(access.Host, access.Port, access.Username, access.RequestsLeft)

_, _ = client.WebUnblocker.SubscriptionCancel(ctx)
_, _ = client.WebUnblocker.SubscriptionPause(ctx)
_, _ = client.WebUnblocker.SubscriptionResume(ctx)
```

## Emails

Rent disposable email mailboxes and read their inbound messages — hits
`/api/v1/emails/*`. Inbox routes are keyed on the order UUID.

```go
prices, _  := client.Emails.Pricing(ctx, "")                          // optional site filter; domains under the `domains` key
q, _       := client.Emails.Quote(ctx, "example.com", "site", "provider")
order, _   := client.Emails.Buy(ctx, "example.com", "site", "provider", "abc-123") // POST /orders
_ = prices

orders, _  := client.Emails.List(ctx, false)                          // GET /orders — includeReleased
mailbox, _ := client.Emails.Get(ctx, order.UUID)                      // GET /{uuid}
msgs, _    := client.Emails.Messages(ctx, order.UUID, 1, 20)          // uuid, page, perPage
for _, m := range msgs { fmt.Println(m.From, m.Subject) }

_ = client.Emails.MarkRead(ctx, order.UUID, msgs[0].ID)
_ = client.Emails.Release(ctx, order.UUID)                            // delete the mailbox
```

## Captcha

Pay-per-use captcha solving (count-on-success). `Solve` submits the task and blocks, polling until the result is ready, failed, or the timeout elapses.

```go
sol, err := client.Captcha.Solve(ctx, "recaptcha_v2", map[string]any{
    "sitekey": "6Le-...",
    "url":     "https://example.com",
}, &eveses.CaptchaSolveParams{TimeoutSec: 180})
if err != nil { log.Fatal(err) }
fmt.Println(sol.Solution)

// Per-solve price list and task history
rates, _ := client.Captcha.Rates(ctx)                       // GET /api/v1/captcha/rates
usage, _ := client.Captcha.Usage(ctx, &eveses.CaptchaUsageParams{Limit: 50})
_ = rates
for _, t := range usage.Data { fmt.Println(t.ID, t.Type, t.Status, t.CostMicroUSD) }
```

## Cloud browser

A real Chrome in the cloud. Start one, connect any CDP client (Playwright, Puppeteer, chromedp) to `WebsocketURL`, release it when done. Billed per started minute plus proxy traffic. Only the params you set are sent.

```go
yes := true
sess, err := client.Browser.Start(ctx, &eveses.BrowserStartParams{
    UseProxy: &yes, ProxyCountry: "de", Record: &yes,
})
if err != nil { log.Fatal(err) }
defer client.Browser.Release(ctx, sess.ID)
fmt.Println(sess.WebsocketURL, sess.LiveViewURL)

// Change the proxy of a running browser without restarting it
_, _ = client.Browser.SetProxy(ctx, sess.ID, &eveses.BrowserProxyParams{Country: "fr", Rotate: &yes})

// After release: the session video (MP4 bytes; 404 until it is ready)
video, _ := client.Browser.Recording(ctx, sess.ID)
_ = os.WriteFile("session.mp4", video, 0o644)

// Prices and limits, running browsers
rates, _ := client.Browser.Rates(ctx)
sessions, _ := client.Browser.List(ctx)

// Profiles keep logins and cookies between sessions
p, _ := client.Browser.CreateProfile(ctx, "shop account")
_, _ = client.Browser.Start(ctx, &eveses.BrowserStartParams{ProfileID: p.ID})
_ = client.Browser.DeleteProfile(ctx, p.ID)
_, _ = rates, sessions
```

See `examples/cloud-browser` for a full chromedp program.

## Search API

Live search results as JSON, billed per request from the wallet.

```go
num := 10
res, err := client.Serp.Search(ctx, eveses.SerpSearchParams{
    Q: "best vpn for travel", Type: "search", Country: "us", Num: &num,
})
if err != nil { log.Fatal(err) }
for _, r := range res.Results { fmt.Println(r["position"], r["title"], r["url"]) }
// res.Raw holds the full JSON (answer box, related searches, ...)

rates, _ := client.Serp.Rates(ctx) // per-type prices in micro-USD
usage, _ := client.Serp.Usage(ctx, &eveses.SerpUsageParams{Limit: 50}) // billed searches + today / 30-day totals
_ = rates
```

## Orders (global)

The unified cross-product order feed — `/api/v1/orders`. Captcha is not here
(see `Captcha.Usage`).

```go
page, _ := client.Orders.List(ctx, &eveses.OrdersListParams{
    Service: []string{"proxy", "numbers"}, Limit: 20,
})
for _, o := range page.Data {
    fmt.Println(o.Source, o.ID, o.Status, o.AmountCents, o.Title)
}
if page.Meta.HasMore { /* fetch next with Cursor: page.Meta.NextCursor */ }

one, _ := client.Orders.Get(ctx, "b1f2-…-uuid")            // OrderView for any product
_ = one
```

## Pricing (aggregate)

Every product's prices in one call — `/api/v1/pricing`.

```go
p, _ := client.Pricing.All(ctx)
fmt.Println(p.Currency, p.Numbers, p.Proxy, p.WebUnblocker, p.Emails, p.Captcha)
```

## Quotas

Remaining prepaid balances — `/api/v1/quotas`. Only products with a
decrementing counter appear.

```go
q, _ := client.Quotas.Get(ctx)
for _, t := range q.Trial        { fmt.Println("trial", t.Service, t.Remaining) }
for _, t := range q.Proxy        { fmt.Println("proxy", t.Provider, t.Remaining) }
for _, t := range q.WebUnblocker { fmt.Println("wu", t.Provider, t.Remaining) }
```

## Me

The authenticated identity plus the token's abilities and product features —
`/api/v1/me`.

```go
me, _ := client.Me.Get(ctx)
fmt.Println(me.Email, me.Abilities)          // e.g. ["*"]
if me.Features["proxy"] { /* show the proxy product entry point */ }

loyalty, _ := client.Me.Loyalty(ctx)         // GET /api/v1/me/loyalty
_ = loyalty
```

## Trial

Inspect the account's trial state and subscribe to trial-eligible services.

```go
st, _ := client.Trial.Status(ctx)
fmt.Println(st.Active, st.Services)
_, _ = client.Trial.Subscribe(ctx, []string{"web-unblocker", "proxies"})
```

## Webhooks

Eveses signs every webhook delivery with HMAC-SHA256 over `"{timestamp}.{body}"` using your endpoint's signing secret.

- Header `X-Eveses-Signature` carries `sha256=<hex>`
- Header `X-Eveses-Timestamp` carries unix seconds

Always verify with the **raw** request body bytes — round-tripping through `json.Unmarshal/json.Marshal` reorders keys and breaks the signature.

```go
http.HandleFunc("/webhooks/eveses", func(w http.ResponseWriter, r *http.Request) {
    rawBody, _ := io.ReadAll(r.Body)
    sig := r.Header.Get("X-Eveses-Signature")
    ts  := r.Header.Get("X-Eveses-Timestamp")

    ok, err := eveses.VerifyWebhook(rawBody, sig, ts, os.Getenv("EVESES_WEBHOOK_SECRET"), 5*time.Minute)
    if err != nil || !ok {
        http.Error(w, "invalid signature", http.StatusBadRequest)
        return
    }

    // ... process the webhook (rawBody is the original JSON) ...
    w.WriteHeader(http.StatusOK)
})
```

Pass `tolerance = 0` to disable the staleness check.

## Errors

Every non-2xx response becomes a typed error. Use `errors.As`:

```go
var authErr *eveses.AuthError
var rlErr   *eveses.RateLimitError
var apiErr  *eveses.Error

switch {
case errors.As(err, &authErr):
    // 401 — bad/expired API key
case errors.As(err, &rlErr):
    // 429 (after 1 retry honouring Retry-After up to 60s)
    fmt.Println("retry after", rlErr.RetryAfter)
case errors.As(err, &apiErr):
    fmt.Println(apiErr.StatusCode, apiErr.Code, apiErr.Message)
}
```

Status code → SDK error mapping:

| HTTP | Type | Code |
| --- | --- | --- |
| 400, 422 | `*Error` | `validation_failed` |
| 401 | `*AuthError` | `unauthenticated` |
| 403 | `*Error` | `forbidden` |
| 404 | `*Error` | `not_found` |
| 429 | `*RateLimitError` | `rate_limited` |
| 5xx | `*Error` | `server_error` |
| other | `*Error` | (empty) |

## Config

```go
client, _ := eveses.New(eveses.Config{
    APIKey:     "sk_…",
    BaseURL:    "https://api.eveses.com",   // optional
    Timeout:    30 * time.Second,           // ignored if HTTPClient is set
    HTTPClient: &http.Client{Timeout: 30 * time.Second},
    UserAgent:  "myapp/1.0",
    DefaultHeaders: map[string]string{"X-Tenant": "acme"},
})
```

## Behaviour notes

- **Auto-retry**: on `429`, the SDK sleeps up to `Retry-After` seconds (capped at 60s, default 1s) and retries once. Subsequent 429s surface as `*RateLimitError`.
- **Bearer auth**: every request carries `Authorization: Bearer <APIKey>`.
- **Idempotency**: when `IdempotencyKey` is set on `CreateNumberParams` (and the proxy/webunblocker/emails buy helpers), it is sent both in the JSON body and as the `Idempotency-Key` HTTP header.
- **Envelope unwrap**: responses of the form `{"data": {...}}` are auto-unwrapped; raw `{...}` objects are accepted too.
- **Concurrent use**: `*Client` is safe to share across goroutines.

## Changelog

### 0.9.1

Current version: **0.9.1**.

- Fixed: `Numbers.CreateBatch`, `Emails.List`, `Emails.Messages`,
  `WebUnblocker.List` and `WebUnblocker.Access` match the API.

### 0.9.0

- New: `client.Serp.Usage` — billed searches, newest first, with request counts and
  spend for today and the last 30 days.

### 0.8.0

- New: `client.Browser` (cloud browser: start, release, proxy switch,
  recording, profiles) and `client.Serp` (Search API).

### 0.7.3

- New: `client.Numbers.Summary(ctx)` returns aggregate counts across your
  number orders.

### 0.7.0 – 0.7.2

Billing service; default base URL is `https://api.eveses.com`; `Version` and
`DefaultUserAgent` stay in step. See `CHANGELOG.md`.

### 0.6.0

- **Per-IP proxy orders can now carry paid options.** `quote` and `purchase`
  accept `extra_requirements` — a map of upstream question id to the buyer's
  answer, for a city, a subnet, an ISP, or multi-device access. The SDKs
  previously built the request from a fixed field list and dropped anything
  else silently: you could pass the options, get no error, and receive a plain
  address.
- These answers **move the price**, often steeply. Measured on one US ISP
  address: $2.00 plain, $5.00 with three-device access, $5.60 with a location
  request on top. Quote with exactly the answers you intend to buy with, or you
  will be shown one price and charged another.
- A free-text answer is a **request, not a reservation**. An order that cannot
  be filled is cancelled and refunded, so the risk is not the buyer's.
- `purchase` also takes optional `extra_requirement_labels`, stored on the
  order so it reads "Multi-device access: 3 Devices" rather than "9: 4".

### 0.5.2

- **The `numbers` namespace now actually exists in the code.** It has been
  documented here since 0.4.0 as the merge of `activations` + `catalog`, but
  the released packages still shipped the old split modules — following this
  README produced a compile/attribute error. The code now matches what this
  document has been promising: `numbers`, plus `me`, `orders`, `pricing` and
  `quotas`. All four SDKs expose the identical surface.
- If you are upgrading from a release where `activations`/`catalog` worked,
  those names are gone: `activations.create` → `numbers.create`, and the
  catalog lookups move under `numbers` as well.

### 0.5.1

- Docs: expanded the Marketplace usage section in the README; patch release.

### 0.5.0

- **NEW `Marketplace`** (`client.Marketplace`) — browse (`Catalog`, `Categories`, `Filters`) and purchase (`Quote`, `Buy`, `Orders`, `Order`, `Reveal`) the account marketplace. The public catalog supports attribute filters (`country` / `origin` / `format` / `twofa`) and `GroupBy = "country" | "attributes"` — with `"attributes"` same-type products collapse into groups carrying `prices_cents` variants.
- **`Proxy.LocationsDetail`** (`client.Proxy.LocationsDetail(ctx, country, proxyType)`) — per-country residential state/city/ISP geo drill-down.
- Default user-agent bumped to `eveses-go/0.5.0`.

### 0.4.0

- **Moved every request path to `/api/v1/*`** (was `/api/account/*` / a v1 mix). The base URL is unchanged.
- **`Numbers`** (`client.Numbers`) — the old `Activations` + `Catalog` modules merged into one, hitting `/api/v1/numbers/*`: orders (`Create`, `Get`, `Sms`, `Cancel`, `Finish`, `Retry`, `Repeat`, `AutoRenew`, `CreateBatch`) and catalog reads (`Pricing`, `Countries`, `Products`, `Carriers`, `States`).
- **`WebUnblocker`** renamed on the wire to `/api/v1/webunblocker/*` (no hyphen); `Purchase` → `Buy` (`POST /orders`), added `List` (`GET /orders`), `Packages` → `Pricing`.
- **`Proxy`** repointed to `/api/v1/proxy/*` (singular); `Purchase` → `Buy` (`POST /orders`), `List`/`Get` under `/orders`, extend/auto-renew under `/orders/{uuid}`, `Packages`/`Catalog` → `Pricing`, added `Quotas`.
- **`Emails`** repointed to `/api/v1/emails/*`; `Purchase` → `Buy` (`POST /orders`), `List` (`GET /orders`), `Domains` → `Pricing` (domains under the `domains` key); inbox routes keyed on the email address.
- **`Captcha`** — kept `Solve`/`Rates`; added `Usage` (`GET /api/v1/captcha/usage`).
- **NEW `Orders`** (`client.Orders`) — unified cross-product order feed (`GET /api/v1/orders` + `/{uuid}`), returning the normalized `OrderView`.
- **NEW `Pricing`** (`client.Pricing`) — aggregate price list (`GET /api/v1/pricing`).
- **NEW `Quotas`** (`client.Quotas`) — remaining prepaid balances (`GET /api/v1/quotas`).
- **NEW `Me`** (`client.Me`) — `GET /api/v1/me` now carries `Abilities` + `Features`; also `Loyalty`.
- **REMOVED `Fingerprints`** — the whole product is gone (module, tests, examples, wiring).

### 0.3.0

- **Proxy** (`client.Proxy`) — residential (per-GB) and static (per-IP: ISP, datacenter, IPv6, sneaker, mobile) proxies: `Packages`, `Endpoints`, `Catalog`, `Locations`, `Quote`, `Purchase`, `List`, `Extend`, `AutoRenew`, `ResetSessions`, `Usage`, `Trial`, and residential subscription control (`SubscriptionCancel` / `SubscriptionPause` / `SubscriptionResume`).
- **WebUnblocker** (`client.WebUnblocker`) — `Packages`, `Quote`, `Purchase`, `Trial`, `Access`, and subscription lifecycle (`SubscriptionCancel` / `SubscriptionPause` / `SubscriptionResume`).
- **Emails** (`client.Emails`) — rentable disposable mailboxes: `Domains`, `Quote`, `Purchase`, `List`, `Get`, `Messages`, `MarkRead`, `Release`.
- **Captcha** (`client.Captcha`) — pay-per-use captcha solving with a blocking, self-polling `Solve`.
- **Fingerprints** (`client.Fingerprints`) — pay-per-use synchronous browser-fingerprint generation: `Generate`, `Random`.
- **Trial** (`client.Trial`) — `Status`, `Subscribe`.
- Renamed the previous `proxies` / `web_unblocker` modules to `proxy` / `webunblocker` with a fuller, typed API surface.

### 0.2.0

- Activations, Wallet, Catalog, Emails modules; webhook signature verification; typed error mapping; automatic 429 retry.

## License

MIT

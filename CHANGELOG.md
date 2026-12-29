# Changelog — github.com/evesescom/go-sdk

All notable changes to this SDK. Versions follow the API's own
[changelog](https://eveses.com/changelog/api); the SDK version and the API
version are deliberately not the same number.

## Unreleased

### Fixed

- `Numbers.CreateBatch` sends `items`, as the API expects, and returns the orders.
  An item that could not be bought has status `failed` and the reason in
  `Raw["message"]`.
- `Emails.Messages` returns the messages, and `Read` is right. Pass the order's
  UUID.
- `Emails.List` returns the inboxes, and `EmailOrder.Email` holds the address.
- `WebUnblocker.Access` and `WebUnblocker.List` read the credentials, quota and
  orders from `GET /api/v1/webunblocker/orders`.

## 0.9.0

### Added

- `Serp.Usage` — billed searches, newest first, with request counts and
  spend for today and the last 30 days (`GET /api/v1/serp/usage`). Filter by
  `Type`, page with `Meta.NextCursor`.

## 0.8.0

### Added

- **Cloud browser.** `client.Browser` starts a real Chrome in the cloud and
  returns a `WebsocketURL` for any CDP client: `Rates`, `Start`, `List`,
  `Release`, `SetProxy` (country, fresh IP, off), `Recording` (MP4 bytes),
  and saved profiles (`Profiles`, `CreateProfile`, `DeleteProfile`).
- **Search API.** `client.Serp` returns live search results as JSON: `Rates`
  and `Search` (search, news, images, places).
- `examples/cloud-browser` (chromedp, its own `go.mod`) and `examples/serp-search`.

## 0.7.3

### Added

- `Numbers.Summary` — `GET /api/v1/numbers/orders/summary`.

## 0.7.2

### Fixed

- `DefaultUserAgent` still announced 0.7.0; it now follows `Version`. All four SDKs report the same version again.

## 0.7.1

### Changed

- Default base URL is now `https://api.eveses.com` (was `https://api.eveses.io`,
  a domain that was never ours). Pass `BaseURL` explicitly to target another host.

## 0.7.0

### Added

- **Billing.** `client.Billing` covers the invoicing surface: read and update the billing
  profile, list, create, fetch and cancel invoices, download an invoice as a
  PDF, and raise an invoice against a deposit that has already settled.
- **Binary responses.** Downloading an invoice PDF returns bytes, not text.
  A `*[]byte` out-param receives the raw body.

## 0.6.0

### Added

- **Proxy paid extras.** `extra_requirements` (and its display labels) are
  carried on both the proxy quote and the proxy purchase, so an add-on a
  buyer paid for reaches the supplier instead of being dropped in transit.

## 0.5.1

### Changed

- README documents the marketplace module.

## 0.5.0

### Added

- **Marketplace module** — catalogue, quote, buy, orders, and credential reveal.
- **Proxy per-country geo drill-down** — state, city and ISP under a country.

## 0.4.0

### Changed

- **Moved to the `/api/v1` surface.** The `/api/account/*` prefix is gone.
- The numbers modules were merged into one.

### Added

- `orders`, `pricing`, `quotas` and account endpoints.

### Removed

- **Fingerprints**, withdrawn from the product with no replacement.

## 0.3.0

### Added

- Proxy, web-unblocker, emails, trial and captcha modules.

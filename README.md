# BookCabin: Flight Search & Aggregation

An HTTP API that searches four airline providers (Garuda Indonesia, Lion Air, Batik Air and AirAsia) in parallel, converts their responses to one format, and returns filtered and ranked results.

The providers are simulated in-process with the supplied JSON files, including their delays and AirAsia's 90% success rate. No external service is needed.

## Setup and run

Requires Go 1.26.5 or newer.

```bash
git clone https://github.com/faisalmazid/bookcabin.git
cd bookcabin
go run ./cmd/server
```

Run it from the repository root. The server listens on `http://127.0.0.1:8080`. All settings are in `cmd/config/config.yaml`; use `-config <path>` to load another file.

Run the tests with:

```bash
go test ./...
```

## Usage

### Search: `POST /api/v1/flights/search`

Bash:

```bash
curl http://127.0.0.1:8080/api/v1/flights/search -d '{
  "origin": "CGK",
  "destination": "DPS",
  "departureDate": "2025-12-15",
  "returnDate": null,
  "passengers": 1,
  "cabinClass": "economy"
}'
```

PowerShell:

```powershell
Invoke-RestMethod http://127.0.0.1:8080/api/v1/flights/search -Method Post -Body '{
  "origin": "CGK", "destination": "DPS", "departureDate": "2025-12-15",
  "returnDate": null, "passengers": 1, "cabinClass": "economy"
}' | ConvertTo-Json -Depth 10
```

Example response, shortened to one of the 13 flights:

```json
{
  "search_criteria": {
    "origin": "CGK",
    "destination": "DPS",
    "departure_date": "2025-12-15",
    "passengers": 1,
    "cabin_class": "economy"
  },
  "metadata": {
    "total_results": 13,
    "providers_queried": 4,
    "providers_succeeded": 4,
    "providers_failed": 0,
    "search_time_ms": 306,
    "cache_hit": false
  },
  "flights": [
    {
      "id": "GA400_GarudaIndonesia",
      "provider": "Garuda Indonesia",
      "airline": {
        "name": "Garuda Indonesia",
        "code": "GA"
      },
      "flight_number": "GA400",
      "departure": {
        "airport": "CGK",
        "city": "Jakarta",
        "datetime": "2025-12-15T06:00:00+07:00",
        "timestamp": 1765753200
      },
      "arrival": {
        "airport": "DPS",
        "city": "Denpasar",
        "datetime": "2025-12-15T08:50:00+08:00",
        "timestamp": 1765759800
      },
      "duration": {
        "total_minutes": 110,
        "formatted": "1h 50m"
      },
      "stops": 0,
      "price": {
        "amount": 1250000,
        "currency": "IDR",
        "formatted": "Rp1.250.000"
      },
      "available_seats": 28,
      "cabin_class": "economy",
      "aircraft": "Boeing 737-800",
      "amenities": [
        "wifi",
        "meal",
        "entertainment"
      ],
      "baggage": {
        "carry_on": "1 piece",
        "checked": "2 pieces"
      }
    }
  ]
}
```

This is the format of the supplied `assignment/expected_result.json`, plus `price.formatted`. `aircraft` is `null` when the provider does not send it.

For a **round trip**, set `returnDate`. The return flights are listed in `return_flights`, which is absent from one-way results:

```
{
  "search_criteria": { ..., "departure_date": "2025-12-15", "return_date": "2025-12-20" },
  "metadata": { ... },
  "flights": [ outbound flights ],
  "return_flights": [ return flights ]
}
```

Full example: [example_result_round_trip.json](assignment/example_result_round_trip.json). Its return flights are sample data, because the supplied data only has CGK to DPS on 2025-12-15.

These optional fields filter and sort the results:

```json
{
  "sortBy": "price_asc",
  "filters": {
    "minPrice": 500000,
    "maxPrice": 1000000,
    "maxStops": 0,
    "maxDurationMinutes": 180,
    "airlines": ["GA", "AirAsia"],
    "departureTime": { "from": "06:00", "to": "12:00" },
    "arrivalTime": { "to": "20:00" }
  }
}
```

- `sortBy` is one of `best_value` (default), `price_asc`, `price_desc`, `duration_asc`, `duration_desc`, `departure_time` or `arrival_time`.
- `airlines` accepts names or codes.
- Times are local to the airport. A range such as `22:00` to `05:00` passes midnight.

### Multi-city: `POST /api/v1/flights/search/multi-city`

Takes 2 to 5 routes. `filters` and `sortBy` work as above and apply to every route.

```bash
curl http://127.0.0.1:8080/api/v1/flights/search/multi-city -d '{
  "segments": [
    { "origin": "CGK", "destination": "DPS", "departureDate": "2025-12-15" },
    { "origin": "DPS", "destination": "SUB", "departureDate": "2025-12-18" }
  ],
  "passengers": 1,
  "cabinClass": "economy"
}'
```

The response has one search result per route, in the order of the request:

```
{
  "trips": [
    { "search_criteria": { "origin": "CGK", ... }, "metadata": { ... }, "flights": [ ... ] },
    { "search_criteria": { "origin": "DPS", ... }, "metadata": { ... }, "flights": [ ... ] }
  ]
}
```

Full example: [example_result_multi_city.json](assignment/example_result_multi_city.json). The flights of its second route are sample data for the same reason.

### Errors

| Status | Meaning |
|---|---|
| 400 | Invalid JSON, an unknown field or invalid values. `details` lists what is wrong. |
| 502 | All providers failed. If only some fail, the other results are returned and `providers_failed` is above 0. |
| 500 | Unexpected error |

## Design choices

```
handler      validates the request
  usecase      scores, filters and sorts
    aggregation  caches, queries providers in parallel, normalizes and merges
      repo         retries, rate limits and decodes, one package per provider
        mock         simulates the airline API
```

**Providers are isolated.** Each repo returns the provider's own format, and `aggregation/normalize` converts it. Each repo gets its API client through an interface, so a real HTTP client can replace the mock.

**A failing provider does not fail the search.** Providers are queried in parallel with a shared 2-second timeout. Temporary failures are retried up to three times, waiting about 100 ms and then 200 ms, with jitter. Every attempt counts towards the provider's rate limit.

**The merged result is cached, before filtering.** Changing a filter or the sort order therefore does not query the providers again. A first search takes about 200 to 400 ms, as long as the slowest provider; a cached one takes about a millisecond. Prices can be up to 5 minutes old. Incomplete results are not cached, so a failed provider is tried again on the next search. Each repo also offers `SearchWithCache` for providers that need their own cache lifetime; the aggregation does not use it.

**Best value** combines price, duration and stops into a score. A higher score ranks first.

```
0.60 × lowest price / price  +  0.25 × shortest duration / duration  +  0.15 / (1 + stops)
```

To adjust the weights, edit `best_value` in `cmd/config/config.yaml` and restart the server. They must not be negative and must add up to 1, otherwise the server does not start.

```yaml
best_value:
  price_weight: 0.6
  duration_weight: 0.25
  stops_weight: 0.15
```

**Times stay local to each airport**, as on a ticket, and the search date is the local date of departure. Durations are calculated from the timestamps with their timezones (WIB, WITA, WIT), not taken from the provider.

**Invalid flights are skipped and logged**, for example when the arrival is not after the departure or a required field is missing. Missing optional fields are accepted. Prices must be in IDR, because they are compared directly.

**Price comparison** is done across providers for the same route and date, because no flight in the supplied data is sold by more than one provider.

### Provider middleware

Caching, retries and rate limiting are not written into the repos. They are generic middleware in `internal/pkg/middleware`, which wrap any call of the form `func(ctx, request) (response, error)`:

| Middleware | What it does |
|---|---|
| `Cache` | Returns a stored response, and stores successful ones |
| `Retry` | Repeats a call after a temporary failure, with exponential backoff and jitter |
| `RateLimit` | Makes a call wait for its turn, or fails if the turn would come after the deadline |

Each repo combines them with `Chain` in its `init.go`:

```go
r.search = pkgMiddleware.Chain(r.searchProvider,
	pkgMiddleware.Retry[modelGeneral.SearchCriteria, []modelLionAir.Flight](
		cfg.Retry.Attempts, cfg.Retry.BaseDelay, isRetryable,
	),
	pkgMiddleware.RateLimit[modelGeneral.SearchCriteria, []modelLionAir.Flight](
		pkgRatelimit.New(cfg.RateLimit.PerSecond, cfg.RateLimit.Burst),
	),
)
```

The order matters: the first middleware is the outermost. A search here runs `Retry → RateLimit → provider`, so every retry also waits for the rate limit. In the opposite order, retries would bypass it.

**To add a middleware:**

1. Create a function in `internal/pkg/middleware` that returns a `Middleware`. This one logs how long each call takes:

   ```go
   func Log[Req, Resp any](log *slog.Logger, provider string) Middleware[Req, Resp] {
   	return func(next Func[Req, Resp]) Func[Req, Resp] {
   		return func(ctx context.Context, req Req) (Resp, error) {
   			start := time.Now()
   			resp, err := next(ctx, req)
   			log.InfoContext(ctx, "provider called",
   				slog.String("provider", provider),
   				slog.Duration("took", time.Since(start)),
   				slog.Any("error", err))
   			return resp, err
   		}
   	}
   }
   ```

   Code before `next` runs before the call, and code after it runs after the call. Returning without calling `next` skips the provider, as `Cache` does.

2. Add it to `Chain` in the repos that need it, at the right position. Placed first, this one measures the whole search including retries; placed last, it measures each attempt.

   ```go
   pkgMiddleware.Log[modelGeneral.SearchCriteria, []modelLionAir.Flight](log, modelLionAir.Name),
   ```

3. If it has settings, add them to `ProviderConfig` in `internal/config/config.go`, including its `validate` method, and to each provider in `cmd/config/config.yaml`.

The searching, normalizing and merging code does not change. A circuit breaker or metrics could be added the same way.

## Demo

`demo` has nine ready-made requests, each with its expected result, in two formats: `requests.http` for the VS Code REST Client extension and `postman_collection.json` for Postman.

**Why there is extra demo data:** the supplied files only have flights from CGK to DPS on 2025-12-15. With them, a round trip always has an empty `return_flights`, and a multi-city search only finds flights for that one route. To show both features with flights in the results, `internal/mock/demo` has copies of the supplied files with 12 made-up flights added:

| Route | Date | Added flights |
|---|---|---|
| DPS to CGK | 2025-12-20 | GA901, JT901, ID901, QZ901 |
| DPS to SUB | 2025-12-18 | GA902, JT902, ID902, QZ902 |
| SUB to CGK | 2025-12-20 | GA903, JT903, ID903, QZ903 |

The supplied flights are unchanged in these copies. The server uses the original files by default; the demo data is only used after step 1.

1. In `internal/mock/mock.go`, add `demo/` to the four `go:embed` lines:

   ```go
   //go:embed demo/garuda_indonesia_search_response.json
   //go:embed demo/lion_air_search_response.json
   //go:embed demo/batik_air_search_response.json
   //go:embed demo/airasia_search_response.json
   ```

2. Start the server with `go run ./cmd/server`. If it is already running, stop it first with Ctrl+C: this loads the new data and empties the cache.

3. Send the requests from top to bottom, in either client:

   - **Postman:** click **Import** and choose `demo/postman_collection.json`. Open a request and click **Send**. Its description has the expected result.
   - **VS Code:** open `demo/requests.http` with the [REST Client](https://marketplace.visualstudio.com/items?itemName=humao.rest-client) extension and click **Send Request** above each request.

   | Request | Shows | Expected result |
   |---|---|---|
   | 1.1 | One way | 13 flights, best value first, `cache_hit` is `false` |
   | 1.2 | Sorting by price, and the cache | 13 flights, cheapest first, `cache_hit` is `true` |
   | 1.3 | Direct flights up to Rp1.000.000 | 5 flights |
   | 1.4 | Two airlines, departing 06:00 to 12:00 | 3 flights |
   | 1.5 | Invalid request | 400 with three problems |
   | 2.1 | Round trip | 13 outbound and 4 return flights |
   | 2.2 | Return before departure | 400 |
   | 3.1 | Multi-city, three routes | 13, 4 and 4 flights |
   | 3.2 | Multi-city with one route | 400 |

4. Afterwards, remove `demo/` from the four lines and restart the server to return to the supplied data.

Rarely, AirAsia still fails after its retries, and its flights are then missing from the results. Send the request again: incomplete results are not cached.

### Simulating slow or failing providers

The delay and success rate of each provider are set under `mock` in `cmd/config/config.yaml`:

```yaml
mock:
  airasia:
    min_delay: 50ms
    max_delay: 150ms
    success_rate: 0.9
```

- Each call takes a random time between `min_delay` and `max_delay`. For a fixed delay, set both to the same value.
- `success_rate` is the share of calls that succeed: above 0, up to 1 (never fails). It applies to each attempt, so with three attempts a rate of 0.9 fails about 1 search in 1,000.

Restart the server after each change, then send request 1.1. Some examples:

| Change | Result |
|---|---|
| `batik_air`: both delays `1s` | 13 flights in about 1 second, because a search waits for the slowest provider. Sent again, it takes about a millisecond, from the cache. |
| `airasia`: both delays `3s` | 9 flights after 2 seconds, `providers_failed` is 1. AirAsia exceeds `aggregation.provider_timeout`. |
| `airasia`: `success_rate: 0.001` | 9 flights, `providers_failed` is 1. AirAsia still fails after its retries. |
| All four: `success_rate: 0.001` | 502, because no provider is available |

To undo the changes, run `git restore cmd/config/config.yaml` and restart the server.

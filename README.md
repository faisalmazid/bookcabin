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

Full example: [example_result_round_trip.json](assignment/example_result_round_trip.json).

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

Full example: [example_result_multi_city.json](assignment/example_result_multi_city.json).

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

## Notes on the supplied data

- The data only contains CGK to DPS on 2025-12-15, so return flights and other routes come back empty.
- That search returns 13 flights. `assignment/expected_result.json` says 15, but the four files contain 13.
- The `timestamp` values in `assignment/expected_result.json` are in 2024 while its `datetime` values are in 2025. The API calculates them from `datetime`.
- Garuda's GA315 lists Surabaya as its destination, but its segments continue to Denpasar. It is treated as CGK to DPS with one stop.
- Batik Air's ID7042 states a travel time of 3h 5m, but its times give 4h 5m. The API returns 4h 5m.
- `assignment/example_result_round_trip.json` and `assignment/example_result_multi_city.json` were added to show the response formats. Their flights numbered 901 and 902 are made up and are not returned by the API.

## Limitations

- The cache and rate limits are kept in memory per server. Running several servers would need a shared store such as Redis.
- Identical searches that arrive together before the cache is filled each query the providers.
- Results are not paginated, since a search returns few flights. Pagination would be applied after sorting, on the cached result.
- With real APIs, the clients would need to receive the search criteria. The mock returns the same data for every search.

package airasia

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"

	modelAirasia "github.com/faisalmazid/bookcabin/internal/model/airasia"
)

var ErrUnavailable = errors.New("airasia: provider unavailable")

func isRetryable(err error) bool {
	return errors.Is(err, ErrUnavailable)
}

func (a *airasia) Search(ctx context.Context, criteria modelAirasia.SearchCriteria) ([]modelAirasia.Flight, error) {
	return a.search(ctx, criteria)
}

func (a *airasia) SearchWithCache(ctx context.Context, criteria modelAirasia.SearchCriteria) ([]modelAirasia.Flight, error) {
	return a.searchWithCache(ctx, criteria)
}

func (a *airasia) searchProvider(ctx context.Context, _ modelAirasia.SearchCriteria) ([]modelAirasia.Flight, error) {
	body, err := a.client.Fetch(ctx)
	if err != nil {
		return nil, fmt.Errorf("airasia: fetch: %w", err)
	}

	var resp modelAirasia.Response
	if err := json.Unmarshal(body, &resp); err != nil {
		return nil, fmt.Errorf("airasia: decode response: %w", err)
	}
	if resp.Status != "ok" {
		return nil, fmt.Errorf("airasia: unexpected response status %q", resp.Status)
	}

	return resp.Flights, nil
}

package garudaindonesia

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"

	modelGarudaIndonesia "github.com/faisalmazid/bookcabin/internal/model/garuda_indonesia"
	modelGeneral "github.com/faisalmazid/bookcabin/internal/model/general"
)

var ErrUnavailable = errors.New("garudaindonesia: provider unavailable")

func isRetryable(err error) bool {
	return errors.Is(err, ErrUnavailable)
}

func (r *garudaindonesia) Search(ctx context.Context, criteria modelGeneral.SearchCriteria) ([]modelGarudaIndonesia.Flight, error) {
	return r.search(ctx, criteria)
}

func (r *garudaindonesia) SearchWithCache(ctx context.Context, criteria modelGeneral.SearchCriteria) ([]modelGarudaIndonesia.Flight, error) {
	return r.searchWithCache(ctx, criteria)
}

func (r *garudaindonesia) searchProvider(ctx context.Context, _ modelGeneral.SearchCriteria) ([]modelGarudaIndonesia.Flight, error) {
	body, err := r.client.Fetch(ctx)
	if err != nil {
		return nil, fmt.Errorf("garudaindonesia: fetch: %w", err)
	}

	var resp modelGarudaIndonesia.Response
	if err := json.Unmarshal(body, &resp); err != nil {
		return nil, fmt.Errorf("garudaindonesia: decode response: %w", err)
	}
	if resp.Status != "success" {
		return nil, fmt.Errorf("garudaindonesia: unexpected response status %q", resp.Status)
	}

	return resp.Flights, nil
}

package lionair

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"

	modelGeneral "github.com/faisalmazid/bookcabin/internal/model/general"
	modelLionAir "github.com/faisalmazid/bookcabin/internal/model/lion_air"
)

var ErrUnavailable = errors.New("lionair: provider unavailable")

func isRetryable(err error) bool {
	return errors.Is(err, ErrUnavailable)
}

func (r *lionair) Search(ctx context.Context, criteria modelGeneral.SearchCriteria) ([]modelLionAir.Flight, error) {
	return r.search(ctx, criteria)
}

func (r *lionair) SearchWithCache(ctx context.Context, criteria modelGeneral.SearchCriteria) ([]modelLionAir.Flight, error) {
	return r.searchWithCache(ctx, criteria)
}

func (r *lionair) searchProvider(ctx context.Context, _ modelGeneral.SearchCriteria) ([]modelLionAir.Flight, error) {
	body, err := r.client.Fetch(ctx)
	if err != nil {
		return nil, fmt.Errorf("lionair: fetch: %w", err)
	}

	var resp modelLionAir.Response
	if err := json.Unmarshal(body, &resp); err != nil {
		return nil, fmt.Errorf("lionair: decode response: %w", err)
	}
	if !resp.Success {
		return nil, errors.New("lionair: unsuccessful response")
	}

	return resp.Data.AvailableFlights, nil
}

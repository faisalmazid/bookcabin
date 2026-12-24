package batikair

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"

	modelBatikAir "github.com/faisalmazid/bookcabin/internal/model/batik_air"
	modelGeneral "github.com/faisalmazid/bookcabin/internal/model/general"
)

var ErrUnavailable = errors.New("batikair: provider unavailable")

func isRetryable(err error) bool {
	return errors.Is(err, ErrUnavailable)
}

func (r *batikair) Search(ctx context.Context, criteria modelGeneral.SearchCriteria) ([]modelBatikAir.Flight, error) {
	return r.search(ctx, criteria)
}

func (r *batikair) SearchWithCache(ctx context.Context, criteria modelGeneral.SearchCriteria) ([]modelBatikAir.Flight, error) {
	return r.searchWithCache(ctx, criteria)
}

func (r *batikair) searchProvider(ctx context.Context, _ modelGeneral.SearchCriteria) ([]modelBatikAir.Flight, error) {
	body, err := r.client.Fetch(ctx)
	if err != nil {
		return nil, fmt.Errorf("batikair: fetch: %w", err)
	}

	var resp modelBatikAir.Response
	if err := json.Unmarshal(body, &resp); err != nil {
		return nil, fmt.Errorf("batikair: decode response: %w", err)
	}
	if resp.Code != 200 {
		return nil, fmt.Errorf("batikair: unexpected response code %d: %s", resp.Code, resp.Message)
	}

	return resp.Results, nil
}

package aggregation

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"slices"
	"sync"

	modelGeneral "github.com/faisalmazid/bookcabin/internal/model/general"
)

var ErrAllProvidersFailed = errors.New("all providers failed")

type Result struct {
	Flights            []modelGeneral.Flight
	ProvidersQueried   int
	ProvidersSucceeded int
	ProvidersFailed    int
	CacheHit           bool
}

func (a *aggregation) SearchProvider(ctx context.Context, criteria modelGeneral.SearchCriteria) (Result, error) {
	key := criteria.CacheKey()
	if result, ok := a.cache.Get(key); ok {
		result.Flights = slices.Clone(result.Flights)
		result.CacheHit = true
		return result, nil
	}

	result, err := a.queryProviders(ctx, criteria)
	if err != nil {
		return result, err
	}
	if result.ProvidersFailed == 0 {
		cached := result
		cached.Flights = slices.Clone(result.Flights)
		a.cache.Set(key, cached)
	}
	return result, nil
}

func (a *aggregation) queryProviders(ctx context.Context, criteria modelGeneral.SearchCriteria) (Result, error) {
	ctx, cancel := context.WithTimeout(ctx, a.timeout)
	defer cancel()

	flights := make([][]modelGeneral.Flight, len(a.providers))
	errs := make([]error, len(a.providers))

	var wg sync.WaitGroup
	for i, p := range a.providers {
		wg.Go(func() {
			flights[i], errs[i] = p.search(ctx, criteria)
		})
	}
	wg.Wait()

	result := Result{Flights: []modelGeneral.Flight{}, ProvidersQueried: len(a.providers)}
	for i, p := range a.providers {
		if errs[i] != nil {
			a.log.ErrorContext(ctx, "provider search failed",
				slog.String("provider", p.name), slog.Any("error", errs[i]))
			result.ProvidersFailed++
			continue
		}
		result.ProvidersSucceeded++
		result.Flights = append(result.Flights, flights[i]...)
	}

	if result.ProvidersSucceeded == 0 {
		return result, fmt.Errorf("%w: %w", ErrAllProvidersFailed, errors.Join(errs...))
	}
	return result, nil
}

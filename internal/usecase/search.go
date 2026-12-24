package usecase

import (
	"context"
	"fmt"
	"time"

	modelGeneral "github.com/faisalmazid/bookcabin/internal/model/general"
)

func (u *usecase) Search(
	ctx context.Context,
	criteria modelGeneral.SearchCriteria,
	filter modelGeneral.Filter,
	sortBy modelGeneral.SortBy,
) (modelGeneral.SearchResult, error) {
	start := time.Now()

	if sortBy == "" {
		sortBy = modelGeneral.SortBestValue
	}
	compare, ok := comparators[sortBy]
	if !ok {
		return modelGeneral.SearchResult{}, fmt.Errorf("%w: %q", ErrInvalidSort, sortBy)
	}

	found, err := u.aggregation.SearchProvider(ctx, criteria)
	if err != nil {
		return modelGeneral.SearchResult{}, fmt.Errorf("search providers: %w", err)
	}

	outbound, inbound := splitTrips(found.Flights, criteria)
	flights := filterAndSort(score(outbound, u.bestValueConfig), filter, compare)
	var returnFlights []modelGeneral.Flight
	if criteria.ReturnDate != "" {
		returnFlights = filterAndSort(score(inbound, u.bestValueConfig), filter, compare)
	}

	return modelGeneral.SearchResult{
		SearchCriteria: criteria,
		Metadata: modelGeneral.Metadata{
			TotalResults:       len(flights) + len(returnFlights),
			ProvidersQueried:   found.ProvidersQueried,
			ProvidersSucceeded: found.ProvidersSucceeded,
			ProvidersFailed:    found.ProvidersFailed,
			SearchTimeMs:       time.Since(start).Milliseconds(),
			CacheHit:           found.CacheHit,
		},
		Flights:       flights,
		ReturnFlights: returnFlights,
	}, nil
}

func splitTrips(
	flights []modelGeneral.Flight,
	criteria modelGeneral.SearchCriteria,
) (outbound, inbound []modelGeneral.Flight) {
	for _, f := range flights {
		if criteria.MatchesOutbound(f) {
			outbound = append(outbound, f)
		} else {
			inbound = append(inbound, f)
		}
	}
	return outbound, inbound
}

func filterAndSort(
	candidates []candidate,
	filter modelGeneral.Filter,
	compare func(a, b candidate) int,
) []modelGeneral.Flight {
	matching := make([]candidate, 0, len(candidates))
	for _, c := range candidates {
		if filter.Matches(c.flight) {
			matching = append(matching, c)
		}
	}
	sortCandidates(matching, compare)

	flights := make([]modelGeneral.Flight, len(matching))
	for i, c := range matching {
		flights[i] = c.flight
	}
	return flights
}

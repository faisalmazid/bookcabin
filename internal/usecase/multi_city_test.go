package usecase

import (
	"context"
	"errors"
	"slices"
	"testing"
	"testing/synctest"
	"time"

	"github.com/faisalmazid/bookcabin/internal/aggregation"
	modelGeneral "github.com/faisalmazid/bookcabin/internal/model/general"
)

type routeAggregation map[string]stubAggregation

func (a routeAggregation) SearchProvider(
	ctx context.Context,
	criteria modelGeneral.SearchCriteria,
) (aggregation.Result, error) {
	return a[criteria.Origin].SearchProvider(ctx, criteria)
}

var multiCityTrips = []modelGeneral.SearchCriteria{
	{Origin: "CGK", Destination: "DPS", DepartureDate: "2025-12-15"},
	{Origin: "DPS", Destination: "SUB", DepartureDate: "2025-12-18"},
}

func TestSearchMultiCity(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		second := newFlight("dps-sub", 900, 6, 60, 0)
		second.Departure.Airport, second.Arrival.Airport = "DPS", "SUB"
		second.Departure.Datetime = second.Departure.Datetime.AddDate(0, 0, 3)
		u := New(weights, routeAggregation{
			"CGK": {delay: 100 * time.Millisecond, result: aggregation.Result{Flights: testFlights()}},
			"DPS": {delay: 300 * time.Millisecond, result: aggregation.Result{Flights: []modelGeneral.Flight{second}, CacheHit: true}},
		})

		start := time.Now()
		result, err := u.SearchMultiCity(t.Context(), multiCityTrips, modelGeneral.Filter{MaxPrice: 1100}, modelGeneral.SortPriceAsc)
		if err != nil {
			t.Fatal(err)
		}
		if took := time.Since(start); took != 300*time.Millisecond {
			t.Errorf("took %v, want 300ms", took)
		}
		if len(result.Trips) != 2 {
			t.Fatalf("got %d trips, want 2", len(result.Trips))
		}
		for i, want := range [][]string{{"slow", "balanced"}, {"dps-sub"}} {
			trip := result.Trips[i]
			if got := ids(trip.Flights); !slices.Equal(got, want) || trip.SearchCriteria != multiCityTrips[i] {
				t.Errorf("trip %d: got %v for %+v, want %v", i, got, trip.SearchCriteria, want)
			}
			if trip.Metadata.CacheHit != (i == 1) {
				t.Errorf("trip %d: got cache hit %t", i, trip.Metadata.CacheHit)
			}
		}
	})
}

func TestSearchMultiCityFailsWhenOneTripFails(t *testing.T) {
	u := New(weights, routeAggregation{"CGK": {}, "DPS": {err: aggregation.ErrAllProvidersFailed}})
	_, err := u.SearchMultiCity(t.Context(), multiCityTrips, modelGeneral.Filter{}, "")
	if !errors.Is(err, aggregation.ErrAllProvidersFailed) {
		t.Errorf("got %v, want ErrAllProvidersFailed", err)
	}
}

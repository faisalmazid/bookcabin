package usecase

import (
	"context"
	"encoding/json"
	"errors"
	"math"
	"slices"
	"testing"
	"testing/synctest"
	"time"

	"github.com/faisalmazid/bookcabin/internal/aggregation"
	"github.com/faisalmazid/bookcabin/internal/config"
	modelGeneral "github.com/faisalmazid/bookcabin/internal/model/general"
)

var weights = config.BestValueConfig{Price: 0.6, Duration: 0.25, Stops: 0.15}

type stubAggregation struct {
	result aggregation.Result
	err    error
	delay  time.Duration
}

func (s stubAggregation) SearchProvider(context.Context, modelGeneral.SearchCriteria) (aggregation.Result, error) {
	time.Sleep(s.delay)
	return s.result, s.err
}

func newFlight(id string, price int64, departHour, minutes, stops int) modelGeneral.Flight {
	depart := time.Date(2025, 12, 15, departHour, 0, 0, 0, time.UTC)
	duration := time.Duration(minutes) * time.Minute
	return modelGeneral.Flight{
		ID:        id,
		Departure: modelGeneral.NewEndpoint("CGK", depart),
		Arrival:   modelGeneral.NewEndpoint("DPS", depart.Add(duration)),
		Duration:  modelGeneral.NewDuration(duration),
		Stops:     stops,
		Price:     modelGeneral.Price{Amount: price, Currency: modelGeneral.CurrencyIDR},
	}
}

func testFlights() []modelGeneral.Flight {
	return []modelGeneral.Flight{
		newFlight("expensive", 2000, 9, 100, 0),
		newFlight("slow", 1000, 6, 400, 1),
		newFlight("balanced", 1100, 12, 110, 0),
		newFlight("same-b", 1500, 7, 120, 0),
		newFlight("same-a", 1500, 7, 120, 0),
	}
}

func ids(flights []modelGeneral.Flight) []string {
	got := []string{}
	for _, f := range flights {
		got = append(got, f.ID)
	}
	return got
}

func TestSearchSorts(t *testing.T) {
	u := New(weights, stubAggregation{result: aggregation.Result{Flights: testFlights()}})
	bestValue := []string{"balanced", "same-a", "same-b", "slow", "expensive"}
	tests := []struct {
		sortBy modelGeneral.SortBy
		want   []string
	}{
		{"", bestValue},
		{modelGeneral.SortBestValue, bestValue},
		{modelGeneral.SortPriceAsc, []string{"slow", "balanced", "same-a", "same-b", "expensive"}},
		{modelGeneral.SortPriceDesc, []string{"expensive", "same-a", "same-b", "balanced", "slow"}},
		{modelGeneral.SortDurationAsc, []string{"expensive", "balanced", "same-a", "same-b", "slow"}},
		{modelGeneral.SortDurationDesc, []string{"slow", "same-a", "same-b", "balanced", "expensive"}},
		{modelGeneral.SortDepartureTime, []string{"slow", "same-a", "same-b", "expensive", "balanced"}},
		{modelGeneral.SortArrivalTime, []string{"same-a", "same-b", "expensive", "slow", "balanced"}},
	}
	for _, tt := range tests {
		t.Run(string(tt.sortBy), func(t *testing.T) {
			result, err := u.Search(t.Context(), modelGeneral.SearchCriteria{}, modelGeneral.Filter{}, tt.sortBy)
			if err != nil {
				t.Fatal(err)
			}
			if got := ids(result.Flights); !slices.Equal(got, tt.want) {
				t.Errorf("got %v, want %v", got, tt.want)
			}
		})
	}
}

func TestSearchRejectsUnknownSort(t *testing.T) {
	_, err := New(weights, stubAggregation{}).
		Search(t.Context(), modelGeneral.SearchCriteria{}, modelGeneral.Filter{}, "cheapest")
	if !errors.Is(err, ErrInvalidSort) {
		t.Errorf("got %v, want ErrInvalidSort", err)
	}
}

func TestSearchFiltersAndReportsMetadata(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		u := New(weights, stubAggregation{
			delay: 285 * time.Millisecond,
			result: aggregation.Result{
				Flights: testFlights(), CacheHit: true,
				ProvidersQueried: 4, ProvidersSucceeded: 3, ProvidersFailed: 1,
			},
		})
		criteria := modelGeneral.SearchCriteria{Origin: "CGK"}

		result, err := u.Search(t.Context(), criteria, modelGeneral.Filter{MaxPrice: 1100}, modelGeneral.SortPriceAsc)
		if err != nil {
			t.Fatal(err)
		}
		if got := ids(result.Flights); !slices.Equal(got, []string{"slow", "balanced"}) {
			t.Errorf("got %v", got)
		}
		want := modelGeneral.Metadata{
			TotalResults: 2, ProvidersQueried: 4, ProvidersSucceeded: 3, ProvidersFailed: 1,
			SearchTimeMs: 285, CacheHit: true,
		}
		if result.Metadata != want || result.SearchCriteria != criteria {
			t.Errorf("got %+v for %+v", result.Metadata, result.SearchCriteria)
		}
	})
}

func TestSearchWithoutMatchesReturnsEmptyList(t *testing.T) {
	result, err := New(weights, stubAggregation{}).
		Search(t.Context(), modelGeneral.SearchCriteria{}, modelGeneral.Filter{}, "")
	if err != nil {
		t.Fatal(err)
	}
	if got, _ := json.Marshal(result.Flights); string(got) != "[]" {
		t.Errorf("got %s, want []", got)
	}
}

func TestSearchReturnsProviderError(t *testing.T) {
	_, err := New(weights, stubAggregation{err: aggregation.ErrAllProvidersFailed}).
		Search(t.Context(), modelGeneral.SearchCriteria{}, modelGeneral.Filter{}, "")
	if !errors.Is(err, aggregation.ErrAllProvidersFailed) {
		t.Errorf("got %v, want ErrAllProvidersFailed", err)
	}
}

func TestScore(t *testing.T) {
	candidates := score([]modelGeneral.Flight{
		newFlight("best", 1000, 6, 100, 0),
		newFlight("double", 2000, 6, 200, 1),
	}, weights)
	for i, want := range []float64{1, 0.5} {
		if got := candidates[i].score; math.Abs(got-want) > 1e-9 {
			t.Errorf("%s: got %f, want %f", candidates[i].flight.ID, got, want)
		}
	}
}

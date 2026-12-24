package usecase

import (
	"encoding/json"
	"slices"
	"strings"
	"testing"

	"github.com/faisalmazid/bookcabin/internal/aggregation"
	modelGeneral "github.com/faisalmazid/bookcabin/internal/model/general"
)

func newReturnFlight(id string, price int64, minutes, stops int) modelGeneral.Flight {
	f := newFlight(id, price, 6, minutes, stops)
	f.Departure = modelGeneral.NewEndpoint("DPS", f.Departure.Datetime.AddDate(0, 0, 5))
	f.Arrival = modelGeneral.NewEndpoint("CGK", f.Arrival.Datetime.AddDate(0, 0, 5))
	return f
}

func TestSearchRoundTripSortsEachDirection(t *testing.T) {
	u := New(weights, stubAggregation{result: aggregation.Result{Flights: []modelGeneral.Flight{
		newReturnFlight("back-long", 1000, 400, 1),
		newFlight("out-cheap", 2000, 6, 400, 1),
		newReturnFlight("back-short", 1100, 100, 0),
		newFlight("out-expensive", 2200, 6, 100, 0),
	}}})
	criteria := modelGeneral.SearchCriteria{
		Origin: "CGK", Destination: "DPS", DepartureDate: "2025-12-15", ReturnDate: "2025-12-20",
	}

	tests := []struct {
		sortBy     modelGeneral.SortBy
		filter     modelGeneral.Filter
		want       []string
		wantReturn []string
	}{
		{modelGeneral.SortPriceAsc, modelGeneral.Filter{}, []string{"out-cheap", "out-expensive"}, []string{"back-long", "back-short"}},
		{modelGeneral.SortBestValue, modelGeneral.Filter{}, []string{"out-expensive", "out-cheap"}, []string{"back-short", "back-long"}},
		{modelGeneral.SortPriceAsc, modelGeneral.Filter{MaxDurationMinutes: 100}, []string{"out-expensive"}, []string{"back-short"}},
	}
	for _, tt := range tests {
		result, err := u.Search(t.Context(), criteria, tt.filter, tt.sortBy)
		if err != nil {
			t.Fatal(err)
		}
		if got := ids(result.Flights); !slices.Equal(got, tt.want) {
			t.Errorf("%s: got %v, want %v", tt.sortBy, got, tt.want)
		}
		if got := ids(result.ReturnFlights); !slices.Equal(got, tt.wantReturn) {
			t.Errorf("%s: got return %v, want %v", tt.sortBy, got, tt.wantReturn)
		}
		if want := len(tt.want) + len(tt.wantReturn); result.Metadata.TotalResults != want {
			t.Errorf("%s: got total %d, want %d", tt.sortBy, result.Metadata.TotalResults, want)
		}
	}
}

func TestSearchShowsReturnFlightsOnlyForRoundTrip(t *testing.T) {
	u := New(weights, stubAggregation{})
	for returnDate, want := range map[string]string{
		"":           `"flights":[]}`,
		"2025-12-20": `"flights":[],"return_flights":[]}`,
	} {
		result, err := u.Search(t.Context(), modelGeneral.SearchCriteria{ReturnDate: returnDate}, modelGeneral.Filter{}, "")
		if err != nil {
			t.Fatal(err)
		}
		body, err := json.Marshal(result)
		if err != nil {
			t.Fatal(err)
		}
		if !strings.HasSuffix(string(body), want) {
			t.Errorf("return date %q: got %s, want it to end with %s", returnDate, body, want)
		}
	}
}

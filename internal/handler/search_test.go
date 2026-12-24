package handler

import (
	"context"
	"encoding/json"
	"errors"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"reflect"
	"strings"
	"testing"

	"github.com/faisalmazid/bookcabin/internal/aggregation"
	modelGeneral "github.com/faisalmazid/bookcabin/internal/model/general"
	"github.com/faisalmazid/bookcabin/internal/usecase"
)

const validBody = `{"origin":"CGK","destination":"DPS","departureDate":"2025-12-15","returnDate":null,"passengers":1,"cabinClass":"economy"}`

type stubUsecase struct {
	err      error
	calls    int
	criteria modelGeneral.SearchCriteria
	trips    []modelGeneral.SearchCriteria
	filter   modelGeneral.Filter
	sortBy   modelGeneral.SortBy
}

func (s *stubUsecase) Search(
	_ context.Context,
	criteria modelGeneral.SearchCriteria,
	filter modelGeneral.Filter,
	sortBy modelGeneral.SortBy,
) (modelGeneral.SearchResult, error) {
	s.calls++
	s.criteria, s.filter, s.sortBy = criteria, filter, sortBy
	return modelGeneral.SearchResult{SearchCriteria: criteria, Flights: []modelGeneral.Flight{}}, s.err
}

func post(u *stubUsecase, body string) *httptest.ResponseRecorder {
	w := httptest.NewRecorder()
	New(slog.New(slog.DiscardHandler), u).Search(w, httptest.NewRequest(http.MethodPost, "/", strings.NewReader(body)))
	return w
}

func TestSearchReturnsResult(t *testing.T) {
	w := post(&stubUsecase{}, validBody)
	want := `{"search_criteria":{"origin":"CGK","destination":"DPS","departure_date":"2025-12-15","passengers":1,"cabin_class":"economy"},` +
		`"metadata":{"total_results":0,"providers_queried":0,"providers_succeeded":0,"providers_failed":0,"search_time_ms":0,"cache_hit":false},` +
		`"flights":[]}`
	if got := strings.TrimSpace(w.Body.String()); w.Code != http.StatusOK || got != want {
		t.Errorf("got %d %s, want 200 %s", w.Code, got, want)
	}
	if got := w.Header().Get("Content-Type"); got != "application/json" {
		t.Errorf("got content type %q", got)
	}
}

func TestSearchPassesRequest(t *testing.T) {
	u := &stubUsecase{}
	w := post(u, `{"origin":"cgk","destination":"dps","departureDate":"2025-12-15","returnDate":"2025-12-20","passengers":2,
		"cabinClass":"Economy","sortBy":"price_asc","filters":{"minPrice":1,"maxPrice":2,"maxStops":0,"maxDurationMinutes":3,
		"airlines":["GA"],"departureTime":{"from":"06:00","to":"12:00"},"arrivalTime":{"to":"23:59"}}}`)
	if w.Code != http.StatusOK {
		t.Fatalf("got %d %s", w.Code, w.Body)
	}

	wantCriteria := modelGeneral.SearchCriteria{
		Origin: "CGK", Destination: "DPS", DepartureDate: "2025-12-15", ReturnDate: "2025-12-20",
		Passengers: 2, CabinClass: modelGeneral.CabinEconomy,
	}
	direct := 0
	wantFilter := modelGeneral.Filter{
		MinPrice: 1, MaxPrice: 2, MaxStops: &direct, MaxDurationMinutes: 3, Airlines: []string{"GA"},
		DepartureTime: modelGeneral.TimeRange{From: "06:00", To: "12:00"},
		ArrivalTime:   modelGeneral.TimeRange{To: "23:59"},
	}
	if u.criteria != wantCriteria || !reflect.DeepEqual(u.filter, wantFilter) || u.sortBy != modelGeneral.SortPriceAsc {
		t.Errorf("got %+v, %+v, %q", u.criteria, u.filter, u.sortBy)
	}
}

func TestSearchRejectsInvalidRequest(t *testing.T) {
	withFilters := func(filters string) string {
		return strings.TrimSuffix(validBody, "}") + `,"filters":` + filters + `}`
	}
	replace := func(old, new string) string { return strings.Replace(validBody, old, new, 1) }

	tests := []struct {
		name, body, want string
	}{
		{"empty body", "", "EOF"},
		{"broken JSON", "{", "unexpected EOF"},
		{"wrong type", replace(`"passengers":1`, `"passengers":"1"`), "passengers"},
		{"unknown field", withFilters(`{"maxHarga":1}`), "maxHarga"},
		{"two objects", validBody + validBody, "single JSON object"},
		{"too large", `{"origin":"` + strings.Repeat("A", maxBodyBytes) + `"}`, "too large"},
		{"no origin", replace("CGK", ""), "origin must be"},
		{"bad destination", replace("DPS", "D1S"), "destination must be"},
		{"same airports", replace("DPS", "cgk"), "must differ"},
		{"bad departure date", replace("2025-12-15", "15-12-2025"), "departureDate must be"},
		{"impossible date", replace("2025-12-15", "2025-02-30"), "departureDate must be"},
		{"bad return date", replace("null", `"soon"`), "returnDate must be null"},
		{"returns before departure", replace("null", `"2025-12-14"`), "returnDate must not be before"},
		{"no passengers", replace(`"passengers":1`, `"passengers":0`), "passengers must be"},
		{"unknown cabin", replace("economy", "vip"), "cabinClass must be"},
		{"negative price", withFilters(`{"minPrice":-1}`), "must not be negative"},
		{"min above max price", withFilters(`{"minPrice":2,"maxPrice":1}`), "must not be above"},
		{"negative stops", withFilters(`{"maxStops":-1}`), "maxStops"},
		{"negative duration", withFilters(`{"maxDurationMinutes":-1}`), "maxDurationMinutes"},
		{"short time", withFilters(`{"departureTime":{"from":"6:00"}}`), "departureTime"},
		{"impossible time", withFilters(`{"arrivalTime":{"to":"25:00"}}`), "arrivalTime"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			u := &stubUsecase{}
			w := post(u, tt.body)
			var resp errorResponse
			if err := json.Unmarshal(w.Body.Bytes(), &resp); err != nil {
				t.Fatal(err)
			}
			if w.Code != http.StatusBadRequest || !strings.Contains(strings.Join(resp.Details, "\n"), tt.want) {
				t.Errorf("got %d %+v, want 400 with %q", w.Code, resp, tt.want)
			}
			if u.calls != 0 {
				t.Error("an invalid request must not start a search")
			}
		})
	}
}

func TestSearchMapsErrors(t *testing.T) {
	tests := []struct {
		err  error
		want int
	}{
		{usecase.ErrInvalidSort, http.StatusBadRequest},
		{aggregation.ErrAllProvidersFailed, http.StatusBadGateway},
		{errors.New("secret detail"), http.StatusInternalServerError},
	}
	for _, tt := range tests {
		w := post(&stubUsecase{err: tt.err}, validBody)
		if w.Code != tt.want || strings.Contains(w.Body.String(), "secret") {
			t.Errorf("%v: got %d %s, want %d", tt.err, w.Code, w.Body, tt.want)
		}
	}
}

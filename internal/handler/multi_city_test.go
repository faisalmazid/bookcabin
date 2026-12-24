package handler

import (
	"context"
	"fmt"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"slices"
	"strings"
	"testing"

	"github.com/faisalmazid/bookcabin/internal/aggregation"
	modelGeneral "github.com/faisalmazid/bookcabin/internal/model/general"
)

func (s *stubUsecase) SearchMultiCity(
	_ context.Context,
	trips []modelGeneral.SearchCriteria,
	filter modelGeneral.Filter,
	sortBy modelGeneral.SortBy,
) (modelGeneral.MultiCityResult, error) {
	s.calls++
	s.trips, s.filter, s.sortBy = trips, filter, sortBy
	return modelGeneral.MultiCityResult{Trips: []modelGeneral.SearchResult{}}, s.err
}

func postMultiCity(u *stubUsecase, segments ...string) *httptest.ResponseRecorder {
	body := fmt.Sprintf(`{"segments":[%s],"passengers":1,"cabinClass":"economy","sortBy":"price_asc","filters":{"maxPrice":5}}`,
		strings.Join(segments, ","))
	w := httptest.NewRecorder()
	New(slog.New(slog.DiscardHandler), u).SearchMultiCity(w, httptest.NewRequest(http.MethodPost, "/", strings.NewReader(body)))
	return w
}

const (
	segmentCGKDPS = `{"origin":"cgk","destination":"DPS","departureDate":"2025-12-18"}`
	segmentDPSSUB = `{"origin":"DPS","destination":"SUB","departureDate":"2025-12-15"}`
)

func TestSearchMultiCityPassesRequest(t *testing.T) {
	u := &stubUsecase{}
	w := postMultiCity(u, segmentCGKDPS, segmentDPSSUB)
	if got := strings.TrimSpace(w.Body.String()); w.Code != http.StatusOK || got != `{"trips":[]}` {
		t.Fatalf("got %d %s", w.Code, got)
	}
	want := []modelGeneral.SearchCriteria{
		{Origin: "CGK", Destination: "DPS", DepartureDate: "2025-12-18", Passengers: 1, CabinClass: modelGeneral.CabinEconomy},
		{Origin: "DPS", Destination: "SUB", DepartureDate: "2025-12-15", Passengers: 1, CabinClass: modelGeneral.CabinEconomy},
	}
	if !slices.Equal(u.trips, want) || u.filter.MaxPrice != 5 || u.sortBy != modelGeneral.SortPriceAsc {
		t.Errorf("got %+v, %+v, %q", u.trips, u.filter, u.sortBy)
	}
}

func TestSearchMultiCityLimitsSegments(t *testing.T) {
	for count, wantCode := range map[int]int{0: 400, 1: 400, 2: 200, 5: 200, 6: 400} {
		w := postMultiCity(&stubUsecase{}, slices.Repeat([]string{segmentCGKDPS}, count)...)
		if w.Code != wantCode {
			t.Errorf("%d segments: got %d %s, want %d", count, w.Code, w.Body, wantCode)
		}
	}
}

func TestSearchMultiCityNamesInvalidSegment(t *testing.T) {
	u := &stubUsecase{}
	w := postMultiCity(u, segmentCGKDPS, `{"origin":"DPS","destination":"SUB","departureDate":"soon"}`)
	if w.Code != http.StatusBadRequest || !strings.Contains(w.Body.String(), "segments[1].departureDate") || u.calls != 0 {
		t.Errorf("got %d %s after %d calls", w.Code, w.Body, u.calls)
	}
}

func TestSearchMultiCityMapsErrors(t *testing.T) {
	w := postMultiCity(&stubUsecase{err: aggregation.ErrAllProvidersFailed}, segmentCGKDPS, segmentDPSSUB)
	if w.Code != http.StatusBadGateway {
		t.Errorf("got %d, want 502", w.Code)
	}
}

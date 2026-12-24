package aggregation

import "testing"

func TestSearchProviderCachesResult(t *testing.T) {
	s := newStubs(t)
	a := s.aggregation()
	search := func(wantHit bool, wantCalls int) {
		t.Helper()
		result, err := a.SearchProvider(t.Context(), validCriteria())
		if err != nil {
			t.Fatal(err)
		}
		if result.CacheHit != wantHit || s.airasia.calls != wantCalls {
			t.Errorf("got (hit %t, %d calls), want (%t, %d)", result.CacheHit, s.airasia.calls, wantHit, wantCalls)
		}
		if len(result.Flights) != 13 || result.ProvidersSucceeded != 4 || result.Flights[0].ID == "modified" {
			t.Errorf("unexpected result: %+v", result)
		}
		result.Flights[0].ID = "modified"
	}

	search(false, 1)
	search(true, 1)
	search(true, 1)
}

func TestSearchProviderDoesNotCacheIncompleteResult(t *testing.T) {
	s := newStubs(t)
	a := s.aggregation()

	s.airasia.err = errProvider
	if result, err := a.SearchProvider(t.Context(), validCriteria()); err != nil || result.ProvidersFailed != 1 {
		t.Fatalf("got (%d failed, %v), want (1, nil)", result.ProvidersFailed, err)
	}

	s.airasia.err = nil
	result, err := a.SearchProvider(t.Context(), validCriteria())
	if err != nil || result.CacheHit || len(result.Flights) != 13 {
		t.Errorf("got (hit %t, %d flights, %v), want (false, 13, nil)", result.CacheHit, len(result.Flights), err)
	}
}

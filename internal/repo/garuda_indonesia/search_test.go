package garudaindonesia

import (
	"context"
	"errors"
	"log/slog"
	"os"
	"testing"
	"time"

	"github.com/faisalmazid/bookcabin/internal/config"
	modelGarudaIndonesia "github.com/faisalmazid/bookcabin/internal/model/garuda_indonesia"
)

type stubClient struct {
	failures int
	hangs    bool
	calls    int
}

func (s *stubClient) Fetch(ctx context.Context) ([]byte, error) {
	s.calls++
	if s.hangs {
		<-ctx.Done()
		return nil, ctx.Err()
	}
	if s.calls <= s.failures {
		return nil, ErrUnavailable
	}
	return os.ReadFile("../../mock/garuda_indonesia_search_response.json")
}

func newTestRepo(client *stubClient) GarudaIndonesiaInterface {
	return New(slog.New(slog.DiscardHandler), config.ProviderConfig{
		Cache:     config.CacheConfig{Size: 10, TTL: time.Minute},
		RateLimit: config.RateLimitConfig{PerSecond: 10, Burst: 10},
		Retry:     config.RetryConfig{Attempts: 3, BaseDelay: time.Millisecond},
	}, client)
}

func TestSearchWithCache(t *testing.T) {
	client := &stubClient{}
	r := newTestRepo(client)

	for range 2 {
		flights, err := r.SearchWithCache(context.Background(), modelGarudaIndonesia.SearchCriteria{})
		if err != nil {
			t.Fatal(err)
		}
		if len(flights) != 3 || flights[0].FlightID != "GA400" {
			t.Fatalf("unexpected flights: %+v", flights)
		}
		flights[0].FlightID = "modified"
	}
	if client.calls != 1 {
		t.Errorf("provider called %d times, want 1", client.calls)
	}
}

func TestSearchDoesNotCache(t *testing.T) {
	client := &stubClient{}
	r := newTestRepo(client)

	for range 2 {
		if _, err := r.Search(context.Background(), modelGarudaIndonesia.SearchCriteria{}); err != nil {
			t.Fatal(err)
		}
	}
	if client.calls != 2 {
		t.Errorf("provider called %d times, want 2", client.calls)
	}
}

func TestSearchHonoursContext(t *testing.T) {
	ctx, cancel := context.WithTimeout(context.Background(), time.Millisecond)
	defer cancel()
	_, err := newTestRepo(&stubClient{hangs: true}).Search(ctx, modelGarudaIndonesia.SearchCriteria{})
	if !errors.Is(err, context.DeadlineExceeded) {
		t.Errorf("got %v, want DeadlineExceeded", err)
	}
}

func TestSearchRetriesTemporaryFailure(t *testing.T) {
	client := &stubClient{failures: 2}
	r := newTestRepo(client)

	flights, err := r.Search(context.Background(), modelGarudaIndonesia.SearchCriteria{})
	if err != nil || len(flights) != 3 {
		t.Errorf("got (%d flights, %v), want (3, nil)", len(flights), err)
	}
	if client.calls != 3 {
		t.Errorf("provider called %d times, want 3", client.calls)
	}
}

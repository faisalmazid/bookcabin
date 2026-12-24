package middleware

import (
	"context"
	"errors"
	"testing"
	"time"

	pkgRatelimit "github.com/faisalmazid/bookcabin/internal/pkg/ratelimit"
)

func TestRateLimit(t *testing.T) {
	calls := 0
	fn := Chain(func(_ context.Context, req string) (string, error) {
		calls++
		return req, nil
	}, RateLimit[string, string](pkgRatelimit.New(0.001, 1)))

	if resp, err := fn(context.Background(), "a"); err != nil || resp != "a" {
		t.Fatalf("got (%q, %v), want (a, nil)", resp, err)
	}

	ctx, cancel := context.WithTimeout(context.Background(), time.Second)
	defer cancel()
	if _, err := fn(ctx, "a"); !errors.Is(err, pkgRatelimit.ErrExceeded) {
		t.Errorf("got %v, want ErrExceeded", err)
	}
	if calls != 1 {
		t.Errorf("provider called %d times, want 1", calls)
	}
}

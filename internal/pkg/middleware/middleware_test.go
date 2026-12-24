package middleware

import (
	"context"
	"errors"
	"slices"
	"strings"
	"testing"
	"time"

	pkgMemcache "github.com/faisalmazid/bookcabin/internal/pkg/memcache"
)

func TestChainOrder(t *testing.T) {
	var got []string
	trace := func(name string) Middleware[string, string] {
		return func(next Func[string, string]) Func[string, string] {
			return func(ctx context.Context, req string) (string, error) {
				got = append(got, name+" in")
				defer func() { got = append(got, name+" out") }()
				return next(ctx, req)
			}
		}
	}
	fn := Chain(func(_ context.Context, req string) (string, error) {
		got = append(got, "call")
		return req, nil
	}, trace("a"), trace("b"))

	if resp, err := fn(context.Background(), "x"); err != nil || resp != "x" {
		t.Fatalf("got (%q, %v), want (x, nil)", resp, err)
	}
	want := []string{"a in", "b in", "call", "b out", "a out"}
	if !slices.Equal(got, want) {
		t.Errorf("got %v, want %v", got, want)
	}
}

func TestCache(t *testing.T) {
	errProvider := errors.New("provider failed")
	calls := 0
	fn := Chain(func(_ context.Context, req string) ([]string, error) {
		calls++
		if calls == 1 {
			return nil, errProvider
		}
		return []string{req}, nil
	}, Cache(pkgMemcache.New[string, []string](10, time.Minute), strings.ToUpper, slices.Clone[[]string]))

	if _, err := fn(context.Background(), "a"); !errors.Is(err, errProvider) {
		t.Fatalf("got %v, want the provider error", err)
	}
	for _, req := range []string{"a", "A", "a"} {
		resp, err := fn(context.Background(), req)
		if err != nil {
			t.Fatal(err)
		}
		if !slices.Equal(resp, []string{"a"}) {
			t.Fatalf("got %v, want [a]", resp)
		}
		resp[0] = "modified"
	}
	if calls != 2 {
		t.Errorf("provider called %d times, want 2", calls)
	}
	if resp, err := fn(context.Background(), "b"); err != nil || !slices.Equal(resp, []string{"b"}) {
		t.Errorf("got (%v, %v), want ([b], nil)", resp, err)
	}
}

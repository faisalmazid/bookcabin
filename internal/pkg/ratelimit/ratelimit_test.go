package ratelimit

import (
	"context"
	"errors"
	"testing"
	"testing/synctest"
	"time"
)

func TestWait(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		l := New(1, 2)

		start := time.Now()
		for i, want := range []time.Duration{0, 0, time.Second, 2 * time.Second} {
			if err := l.Wait(context.Background()); err != nil {
				t.Fatal(err)
			}
			if got := time.Since(start); got != want {
				t.Errorf("event %d after %v, want %v", i, got, want)
			}
		}

		start = time.Now()
		ctx, cancel := context.WithTimeout(context.Background(), 100*time.Millisecond)
		defer cancel()
		if err := l.Wait(ctx); !errors.Is(err, ErrExceeded) {
			t.Errorf("got %v, want ErrExceeded", err)
		}
		if got := time.Since(start); got != 0 {
			t.Errorf("rejected after %v, want immediately", got)
		}

		ctx, cancel = context.WithCancel(context.Background())
		time.AfterFunc(100*time.Millisecond, cancel)
		if err := l.Wait(ctx); !errors.Is(err, context.Canceled) || errors.Is(err, ErrExceeded) {
			t.Errorf("got %v, want only Canceled", err)
		}
	})
}

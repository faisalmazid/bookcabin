package middleware

import (
	"context"
	"errors"
	"testing"
	"testing/synctest"
	"time"
)

func TestRetry(t *testing.T) {
	errTemporary := errors.New("temporary")
	errPermanent := errors.New("permanent")

	tests := []struct {
		name             string
		errs             []error
		timeout          time.Duration
		wantCalls        int
		wantErr          error
		minWait, maxWait time.Duration
	}{
		{"succeeds at once", []error{nil}, time.Second, 1, nil, 0, 0},
		{"succeeds on second call", []error{errTemporary, nil}, time.Second, 2, nil,
			50 * time.Millisecond, 100 * time.Millisecond},
		{"gives up after three calls", []error{errTemporary, errTemporary, errTemporary}, time.Second, 3, errTemporary,
			150 * time.Millisecond, 300 * time.Millisecond},
		{"permanent error", []error{errPermanent}, time.Second, 1, errPermanent, 0, 0},
		{"deadline during wait", []error{errTemporary}, 10 * time.Millisecond, 1, context.DeadlineExceeded,
			10 * time.Millisecond, 10 * time.Millisecond},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			synctest.Test(t, func(t *testing.T) {
				ctx, cancel := context.WithTimeout(t.Context(), tt.timeout)
				defer cancel()

				calls := 0
				call := Chain(func(context.Context, string) (int, error) {
					calls++
					return calls, tt.errs[calls-1]
				}, Retry[string, int](3, 100*time.Millisecond, func(err error) bool {
					return errors.Is(err, errTemporary)
				}))

				start := time.Now()
				_, err := call(ctx, "")
				if !errors.Is(err, tt.wantErr) {
					t.Errorf("got error %v, want %v", err, tt.wantErr)
				}
				if calls != tt.wantCalls {
					t.Errorf("got %d calls, want %d", calls, tt.wantCalls)
				}
				if wait := time.Since(start); wait < tt.minWait || wait > tt.maxWait {
					t.Errorf("waited %s, want %s to %s", wait, tt.minWait, tt.maxWait)
				}
			})
		})
	}
}

package middleware

import (
	"context"
	"errors"
	"math/rand/v2"
	"time"
)

func Retry[Req, Resp any](
	attempts int,
	baseDelay time.Duration,
	retryable func(error) bool,
) Middleware[Req, Resp] {
	return func(next Func[Req, Resp]) Func[Req, Resp] {
		return func(ctx context.Context, req Req) (Resp, error) {
			delay := baseDelay
			for attempt := 1; ; attempt++ {
				resp, err := next(ctx, req)
				if err == nil || attempt >= attempts || !retryable(err) {
					return resp, err
				}

				if ctxErr := sleep(ctx, jitter(delay)); ctxErr != nil {
					return resp, errors.Join(err, ctxErr)
				}
				delay *= 2
			}
		}
	}
}

func jitter(d time.Duration) time.Duration {
	return d/2 + rand.N(d/2+1)
}

func sleep(ctx context.Context, d time.Duration) error {
	timer := time.NewTimer(d)
	defer timer.Stop()

	select {
	case <-ctx.Done():
		return ctx.Err()
	case <-timer.C:
		return nil
	}
}

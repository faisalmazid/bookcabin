package middleware

import (
	"context"

	pkgRatelimit "github.com/faisalmazid/bookcabin/internal/pkg/ratelimit"
)

func RateLimit[Req, Resp any](limiter *pkgRatelimit.Limiter) Middleware[Req, Resp] {
	return func(next Func[Req, Resp]) Func[Req, Resp] {
		return func(ctx context.Context, req Req) (Resp, error) {
			if err := limiter.Wait(ctx); err != nil {
				var zero Resp
				return zero, err
			}
			return next(ctx, req)
		}
	}
}

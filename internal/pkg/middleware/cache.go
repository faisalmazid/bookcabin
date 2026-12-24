package middleware

import (
	"context"

	pkgMemcache "github.com/faisalmazid/bookcabin/internal/pkg/memcache"
)

func Cache[Req, Resp any, K comparable](
	cache *pkgMemcache.Cache[K, Resp],
	key func(Req) K,
	clone func(Resp) Resp,
) Middleware[Req, Resp] {
	return func(next Func[Req, Resp]) Func[Req, Resp] {
		return func(ctx context.Context, req Req) (Resp, error) {
			k := key(req)
			if resp, ok := cache.Get(k); ok {
				return clone(resp), nil
			}

			resp, err := next(ctx, req)
			if err != nil {
				return resp, err
			}
			cache.Set(k, clone(resp))
			return resp, nil
		}
	}
}

package middleware

import "context"

type Func[Req, Resp any] func(ctx context.Context, req Req) (Resp, error)

type Middleware[Req, Resp any] func(next Func[Req, Resp]) Func[Req, Resp]

func Chain[Req, Resp any](fn Func[Req, Resp], mws ...Middleware[Req, Resp]) Func[Req, Resp] {
	for i := len(mws) - 1; i >= 0; i-- {
		fn = mws[i](fn)
	}
	return fn
}

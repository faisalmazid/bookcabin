package batikair

import (
	"context"
	"log/slog"
	"slices"

	"github.com/faisalmazid/bookcabin/internal/config"
	modelBatikAir "github.com/faisalmazid/bookcabin/internal/model/batik_air"
	pkgMemcache "github.com/faisalmazid/bookcabin/internal/pkg/memcache"
	pkgMiddleware "github.com/faisalmazid/bookcabin/internal/pkg/middleware"
	pkgRatelimit "github.com/faisalmazid/bookcabin/internal/pkg/ratelimit"
)

type Client interface {
	Fetch(ctx context.Context) ([]byte, error)
}

type BatikAirInterface interface {
	Search(ctx context.Context, criteria modelBatikAir.SearchCriteria) ([]modelBatikAir.Flight, error)
	SearchWithCache(ctx context.Context, criteria modelBatikAir.SearchCriteria) ([]modelBatikAir.Flight, error)
}

type batikair struct {
	log    *slog.Logger
	client Client

	search          pkgMiddleware.Func[modelBatikAir.SearchCriteria, []modelBatikAir.Flight]
	searchWithCache pkgMiddleware.Func[modelBatikAir.SearchCriteria, []modelBatikAir.Flight]
}

func New(log *slog.Logger, cfg config.ProviderConfig, client Client) BatikAirInterface {
	r := &batikair{
		log:    log,
		client: client,
	}
	r.search = pkgMiddleware.Chain(r.searchProvider,
		pkgMiddleware.Retry[modelBatikAir.SearchCriteria, []modelBatikAir.Flight](
			cfg.Retry.Attempts, cfg.Retry.BaseDelay, isRetryable,
		),
		pkgMiddleware.RateLimit[modelBatikAir.SearchCriteria, []modelBatikAir.Flight](
			pkgRatelimit.New(cfg.RateLimit.PerSecond, cfg.RateLimit.Burst),
		),
	)
	r.searchWithCache = pkgMiddleware.Chain(r.search,
		pkgMiddleware.Cache(
			pkgMemcache.New[string, []modelBatikAir.Flight](cfg.Cache.Size, cfg.Cache.TTL),
			modelBatikAir.SearchCriteria.CacheKey,
			slices.Clone[[]modelBatikAir.Flight],
		),
	)
	return r
}

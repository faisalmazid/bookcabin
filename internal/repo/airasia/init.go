package airasia

import (
	"context"
	"log/slog"
	"slices"

	"github.com/faisalmazid/bookcabin/internal/config"
	modelAirasia "github.com/faisalmazid/bookcabin/internal/model/airasia"
	modelGeneral "github.com/faisalmazid/bookcabin/internal/model/general"
	pkgMemcache "github.com/faisalmazid/bookcabin/internal/pkg/memcache"
	pkgMiddleware "github.com/faisalmazid/bookcabin/internal/pkg/middleware"
	pkgRatelimit "github.com/faisalmazid/bookcabin/internal/pkg/ratelimit"
)

type Client interface {
	Fetch(ctx context.Context) ([]byte, error)
}

type AirAsiaInterface interface {
	Search(ctx context.Context, criteria modelGeneral.SearchCriteria) ([]modelAirasia.Flight, error)
	SearchWithCache(ctx context.Context, criteria modelGeneral.SearchCriteria) ([]modelAirasia.Flight, error)
}

type airasia struct {
	log    *slog.Logger
	client Client

	search          pkgMiddleware.Func[modelGeneral.SearchCriteria, []modelAirasia.Flight]
	searchWithCache pkgMiddleware.Func[modelGeneral.SearchCriteria, []modelAirasia.Flight]
}

func New(log *slog.Logger, cfg config.ProviderConfig, client Client) AirAsiaInterface {
	a := &airasia{
		log:    log,
		client: client,
	}
	a.search = pkgMiddleware.Chain(a.searchProvider,
		pkgMiddleware.Retry[modelGeneral.SearchCriteria, []modelAirasia.Flight](
			cfg.Retry.Attempts, cfg.Retry.BaseDelay, isRetryable,
		),
		pkgMiddleware.RateLimit[modelGeneral.SearchCriteria, []modelAirasia.Flight](
			pkgRatelimit.New(cfg.RateLimit.PerSecond, cfg.RateLimit.Burst),
		),
	)
	a.searchWithCache = pkgMiddleware.Chain(a.search,
		pkgMiddleware.Cache(
			pkgMemcache.New[string, []modelAirasia.Flight](cfg.Cache.Size, cfg.Cache.TTL),
			modelGeneral.SearchCriteria.CacheKey,
			slices.Clone[[]modelAirasia.Flight],
		),
	)
	return a
}

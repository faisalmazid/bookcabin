package lionair

import (
	"context"
	"log/slog"
	"slices"

	"github.com/faisalmazid/bookcabin/internal/config"
	modelGeneral "github.com/faisalmazid/bookcabin/internal/model/general"
	modelLionAir "github.com/faisalmazid/bookcabin/internal/model/lion_air"
	pkgMemcache "github.com/faisalmazid/bookcabin/internal/pkg/memcache"
	pkgMiddleware "github.com/faisalmazid/bookcabin/internal/pkg/middleware"
	pkgRatelimit "github.com/faisalmazid/bookcabin/internal/pkg/ratelimit"
)

type Client interface {
	Fetch(ctx context.Context) ([]byte, error)
}

type LionAirInterface interface {
	Search(ctx context.Context, criteria modelGeneral.SearchCriteria) ([]modelLionAir.Flight, error)
	SearchWithCache(ctx context.Context, criteria modelGeneral.SearchCriteria) ([]modelLionAir.Flight, error)
}

type lionair struct {
	log    *slog.Logger
	client Client

	search          pkgMiddleware.Func[modelGeneral.SearchCriteria, []modelLionAir.Flight]
	searchWithCache pkgMiddleware.Func[modelGeneral.SearchCriteria, []modelLionAir.Flight]
}

func New(log *slog.Logger, cfg config.ProviderConfig, client Client) LionAirInterface {
	r := &lionair{
		log:    log,
		client: client,
	}
	r.search = pkgMiddleware.Chain(r.searchProvider,
		pkgMiddleware.Retry[modelGeneral.SearchCriteria, []modelLionAir.Flight](
			cfg.Retry.Attempts, cfg.Retry.BaseDelay, isRetryable,
		),
		pkgMiddleware.RateLimit[modelGeneral.SearchCriteria, []modelLionAir.Flight](
			pkgRatelimit.New(cfg.RateLimit.PerSecond, cfg.RateLimit.Burst),
		),
	)
	r.searchWithCache = pkgMiddleware.Chain(r.search,
		pkgMiddleware.Cache(
			pkgMemcache.New[string, []modelLionAir.Flight](cfg.Cache.Size, cfg.Cache.TTL),
			modelGeneral.SearchCriteria.CacheKey,
			slices.Clone[[]modelLionAir.Flight],
		),
	)
	return r
}

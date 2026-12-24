package garudaindonesia

import (
	"context"
	"log/slog"
	"slices"

	"github.com/faisalmazid/bookcabin/internal/config"
	modelGarudaIndonesia "github.com/faisalmazid/bookcabin/internal/model/garuda_indonesia"
	modelGeneral "github.com/faisalmazid/bookcabin/internal/model/general"
	pkgMemcache "github.com/faisalmazid/bookcabin/internal/pkg/memcache"
	pkgMiddleware "github.com/faisalmazid/bookcabin/internal/pkg/middleware"
	pkgRatelimit "github.com/faisalmazid/bookcabin/internal/pkg/ratelimit"
)

type Client interface {
	Fetch(ctx context.Context) ([]byte, error)
}

type GarudaIndonesiaInterface interface {
	Search(ctx context.Context, criteria modelGeneral.SearchCriteria) ([]modelGarudaIndonesia.Flight, error)
	SearchWithCache(ctx context.Context, criteria modelGeneral.SearchCriteria) ([]modelGarudaIndonesia.Flight, error)
}

type garudaindonesia struct {
	log    *slog.Logger
	client Client

	search          pkgMiddleware.Func[modelGeneral.SearchCriteria, []modelGarudaIndonesia.Flight]
	searchWithCache pkgMiddleware.Func[modelGeneral.SearchCriteria, []modelGarudaIndonesia.Flight]
}

func New(log *slog.Logger, cfg config.ProviderConfig, client Client) GarudaIndonesiaInterface {
	r := &garudaindonesia{
		log:    log,
		client: client,
	}
	r.search = pkgMiddleware.Chain(r.searchProvider,
		pkgMiddleware.Retry[modelGeneral.SearchCriteria, []modelGarudaIndonesia.Flight](
			cfg.Retry.Attempts, cfg.Retry.BaseDelay, isRetryable,
		),
		pkgMiddleware.RateLimit[modelGeneral.SearchCriteria, []modelGarudaIndonesia.Flight](
			pkgRatelimit.New(cfg.RateLimit.PerSecond, cfg.RateLimit.Burst),
		),
	)
	r.searchWithCache = pkgMiddleware.Chain(r.search,
		pkgMiddleware.Cache(
			pkgMemcache.New[string, []modelGarudaIndonesia.Flight](cfg.Cache.Size, cfg.Cache.TTL),
			modelGeneral.SearchCriteria.CacheKey,
			slices.Clone[[]modelGarudaIndonesia.Flight],
		),
	)
	return r
}

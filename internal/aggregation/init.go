package aggregation

import (
	"context"
	"log/slog"
	"time"

	aggregationNormalize "github.com/faisalmazid/bookcabin/internal/aggregation/normalize"
	"github.com/faisalmazid/bookcabin/internal/config"
	modelAirasia "github.com/faisalmazid/bookcabin/internal/model/airasia"
	modelBatikAir "github.com/faisalmazid/bookcabin/internal/model/batik_air"
	modelGarudaIndonesia "github.com/faisalmazid/bookcabin/internal/model/garuda_indonesia"
	modelGeneral "github.com/faisalmazid/bookcabin/internal/model/general"
	modelLionAir "github.com/faisalmazid/bookcabin/internal/model/lion_air"
	pkgMemcache "github.com/faisalmazid/bookcabin/internal/pkg/memcache"
	repoAirasia "github.com/faisalmazid/bookcabin/internal/repo/airasia"
	repoBatikAir "github.com/faisalmazid/bookcabin/internal/repo/batik_air"
	repoGarudaIndonesia "github.com/faisalmazid/bookcabin/internal/repo/garuda_indonesia"
	repoLionAir "github.com/faisalmazid/bookcabin/internal/repo/lion_air"
)

type AggregationInterface interface {
	SearchProvider(ctx context.Context, criteria modelGeneral.SearchCriteria) (Result, error)
}

type aggregation struct {
	log       *slog.Logger
	timeout   time.Duration
	cache     *pkgMemcache.Cache[string, Result]
	providers []provider
}

func New(
	log *slog.Logger,
	cfg config.AggregationConfig,
	garudaIndonesia repoGarudaIndonesia.GarudaIndonesiaInterface,
	lionAir repoLionAir.LionAirInterface,
	batikAir repoBatikAir.BatikAirInterface,
	airAsia repoAirasia.AirAsiaInterface,
) AggregationInterface {
	return &aggregation{
		log:     log,
		timeout: cfg.ProviderTimeout,
		cache:   pkgMemcache.New[string, Result](cfg.Cache.Size, cfg.Cache.TTL),
		providers: []provider{
			newProvider(log, modelGarudaIndonesia.Name, garudaIndonesia.Search, modelGarudaIndonesia.SearchCriteria{}, aggregationNormalize.GarudaIndonesia),
			newProvider(log, modelLionAir.Name, lionAir.Search, modelLionAir.SearchCriteria{}, aggregationNormalize.LionAir),
			newProvider(log, modelBatikAir.Name, batikAir.Search, modelBatikAir.SearchCriteria{}, aggregationNormalize.BatikAir),
			newProvider(log, modelAirasia.Name, airAsia.Search, modelAirasia.SearchCriteria{}, aggregationNormalize.AirAsia),
		},
	}
}

type provider struct {
	name   string
	search func(ctx context.Context, criteria modelGeneral.SearchCriteria) ([]modelGeneral.Flight, error)
}

func newProvider[C, F any](
	log *slog.Logger,
	name string,
	search func(context.Context, C) ([]F, error),
	providerCriteria C,
	normalize func(F) (modelGeneral.Flight, error),
) provider {
	return provider{
		name: name,
		search: func(ctx context.Context, criteria modelGeneral.SearchCriteria) ([]modelGeneral.Flight, error) {
			raws, err := search(ctx, providerCriteria)
			if err != nil {
				return nil, err
			}

			flights := make([]modelGeneral.Flight, 0, len(raws))
			for _, raw := range raws {
				flight, err := normalize(raw)
				if err != nil {
					log.WarnContext(ctx, "skipping invalid flight",
						slog.String("provider", name), slog.Any("error", err), slog.Any("flight", raw))
					continue
				}
				if criteria.Matches(flight) {
					flights = append(flights, flight)
				}
			}
			return flights, nil
		},
	}
}

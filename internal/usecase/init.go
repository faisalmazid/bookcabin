package usecase

import (
	"context"

	"github.com/faisalmazid/bookcabin/internal/aggregation"
	"github.com/faisalmazid/bookcabin/internal/config"
	modelGeneral "github.com/faisalmazid/bookcabin/internal/model/general"
)

type UsecaseInterface interface {
	Search(
		ctx context.Context,
		criteria modelGeneral.SearchCriteria,
		filter modelGeneral.Filter,
		sortBy modelGeneral.SortBy,
	) (modelGeneral.SearchResult, error)
	SearchMultiCity(
		ctx context.Context,
		trips []modelGeneral.SearchCriteria,
		filter modelGeneral.Filter,
		sortBy modelGeneral.SortBy,
	) (modelGeneral.MultiCityResult, error)
}

type usecase struct {
	bestValueConfig config.BestValueConfig
	aggregation     aggregation.AggregationInterface
}

func New(cfg config.BestValueConfig, aggregation aggregation.AggregationInterface) UsecaseInterface {
	return &usecase{bestValueConfig: cfg, aggregation: aggregation}
}

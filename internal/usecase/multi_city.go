package usecase

import (
	"context"
	"sync"

	modelGeneral "github.com/faisalmazid/bookcabin/internal/model/general"
)

func (u *usecase) SearchMultiCity(
	ctx context.Context,
	trips []modelGeneral.SearchCriteria,
	filter modelGeneral.Filter,
	sortBy modelGeneral.SortBy,
) (modelGeneral.MultiCityResult, error) {
	results := make([]modelGeneral.SearchResult, len(trips))
	errs := make([]error, len(trips))

	var wg sync.WaitGroup
	for i, criteria := range trips {
		wg.Go(func() {
			results[i], errs[i] = u.Search(ctx, criteria, filter, sortBy)
		})
	}
	wg.Wait()

	for _, err := range errs {
		if err != nil {
			return modelGeneral.MultiCityResult{}, err
		}
	}
	return modelGeneral.MultiCityResult{Trips: results}, nil
}

package usecase

import (
	"cmp"
	"errors"
	"slices"

	modelGeneral "github.com/faisalmazid/bookcabin/internal/model/general"
)

var ErrInvalidSort = errors.New("invalid sort")

var comparators = map[modelGeneral.SortBy]func(a, b candidate) int{
	modelGeneral.SortBestValue:     func(a, b candidate) int { return cmp.Compare(b.score, a.score) },
	modelGeneral.SortPriceAsc:      comparePrice,
	modelGeneral.SortPriceDesc:     func(a, b candidate) int { return comparePrice(b, a) },
	modelGeneral.SortDurationAsc:   compareDuration,
	modelGeneral.SortDurationDesc:  func(a, b candidate) int { return compareDuration(b, a) },
	modelGeneral.SortDepartureTime: func(a, b candidate) int { return a.flight.Departure.Datetime.Compare(b.flight.Departure.Datetime) },
	modelGeneral.SortArrivalTime:   func(a, b candidate) int { return a.flight.Arrival.Datetime.Compare(b.flight.Arrival.Datetime) },
}

func comparePrice(a, b candidate) int {
	return cmp.Compare(a.flight.Price.Amount, b.flight.Price.Amount)
}

func compareDuration(a, b candidate) int {
	return cmp.Compare(a.flight.Duration.TotalMinutes, b.flight.Duration.TotalMinutes)
}

func sortCandidates(candidates []candidate, compare func(a, b candidate) int) {
	slices.SortFunc(candidates, func(a, b candidate) int {
		return cmp.Or(compare(a, b), comparePrice(a, b), cmp.Compare(a.flight.ID, b.flight.ID))
	})
}

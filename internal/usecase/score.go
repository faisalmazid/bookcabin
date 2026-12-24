package usecase

import (
	"github.com/faisalmazid/bookcabin/internal/config"
	modelGeneral "github.com/faisalmazid/bookcabin/internal/model/general"
)

type candidate struct {
	flight modelGeneral.Flight
	score  float64
}

func score(flights []modelGeneral.Flight, weights config.BestValueConfig) []candidate {
	if len(flights) == 0 {
		return nil
	}

	minPrice, minMinutes := flights[0].Price.Amount, minutes(flights[0])
	for _, f := range flights {
		minPrice = min(minPrice, f.Price.Amount)
		minMinutes = min(minMinutes, minutes(f))
	}

	candidates := make([]candidate, len(flights))
	for i, f := range flights {
		candidates[i] = candidate{
			flight: f,
			score: weights.Price*float64(minPrice)/float64(f.Price.Amount) +
				weights.Duration*float64(minMinutes)/float64(minutes(f)) +
				weights.Stops/float64(1+f.Stops),
		}
	}
	return candidates
}

func minutes(f modelGeneral.Flight) int {
	return max(1, f.Duration.TotalMinutes)
}

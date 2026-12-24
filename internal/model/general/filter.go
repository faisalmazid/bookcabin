package general

import (
	"slices"
	"strings"
)

type Filter struct {
	MinPrice           int64
	MaxPrice           int64
	MaxStops           *int
	MaxDurationMinutes int
	Airlines           []string
	DepartureTime      TimeRange
	ArrivalTime        TimeRange
}

type TimeRange struct {
	From string
	To   string
}

func (r TimeRange) contains(e Endpoint) bool {
	t := e.Datetime.Format("15:04")
	afterFrom := r.From == "" || t >= r.From
	beforeTo := r.To == "" || t <= r.To
	if r.From != "" && r.To != "" && r.From > r.To {
		return afterFrom || beforeTo
	}
	return afterFrom && beforeTo
}

func (f Filter) Matches(flight Flight) bool {
	return flight.Price.Amount >= f.MinPrice &&
		(f.MaxPrice == 0 || flight.Price.Amount <= f.MaxPrice) &&
		(f.MaxStops == nil || flight.Stops <= *f.MaxStops) &&
		(f.MaxDurationMinutes == 0 || flight.Duration.TotalMinutes <= f.MaxDurationMinutes) &&
		(len(f.Airlines) == 0 || slices.ContainsFunc(f.Airlines, flight.Airline.is)) &&
		f.DepartureTime.contains(flight.Departure) &&
		f.ArrivalTime.contains(flight.Arrival)
}

func (a Airline) is(nameOrCode string) bool {
	return strings.EqualFold(nameOrCode, a.Name) || strings.EqualFold(nameOrCode, a.Code)
}

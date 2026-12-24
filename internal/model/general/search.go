package general

import (
	"fmt"
	"strings"
	"time"
)

type SearchCriteria struct {
	Origin        string     `json:"origin"`
	Destination   string     `json:"destination"`
	DepartureDate string     `json:"departure_date"`
	ReturnDate    string     `json:"return_date,omitempty"`
	Passengers    int        `json:"passengers"`
	CabinClass    CabinClass `json:"cabin_class"`
}

func (c SearchCriteria) CacheKey() string {
	return fmt.Sprintf("%q|%q|%q|%q|%d|%q",
		strings.ToUpper(c.Origin), strings.ToUpper(c.Destination),
		c.DepartureDate, c.ReturnDate, c.Passengers, c.CabinClass)
}

func (c SearchCriteria) Matches(f Flight) bool {
	if c.MatchesOutbound(f) {
		return true
	}

	if c.ReturnDate == "" {
		return false
	}

	inbound := c
	inbound.Origin, inbound.Destination = c.Destination, c.Origin
	inbound.DepartureDate = c.ReturnDate
	return inbound.MatchesOutbound(f)
}

func (c SearchCriteria) MatchesOutbound(f Flight) bool {
	return (c.Origin == "" || strings.EqualFold(f.Departure.Airport, c.Origin)) &&
		(c.Destination == "" || strings.EqualFold(f.Arrival.Airport, c.Destination)) &&
		(c.DepartureDate == "" || f.Departure.Datetime.Format(time.DateOnly) == c.DepartureDate) &&
		(c.CabinClass == "" || f.CabinClass == c.CabinClass) &&
		f.AvailableSeats >= c.Passengers
}

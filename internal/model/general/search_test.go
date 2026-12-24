package general

import (
	"testing"
	"time"
)

func TestMatches(t *testing.T) {
	depart := time.Date(2025, 12, 15, 0, 30, 0, 0, time.FixedZone("WIB", 7*60*60))
	flight := Flight{
		Departure:      NewEndpoint("CGK", depart),
		Arrival:        NewEndpoint("DPS", depart.Add(2*time.Hour)),
		AvailableSeats: 10,
		CabinClass:     CabinEconomy,
	}
	full := SearchCriteria{
		Origin: "CGK", Destination: "DPS", DepartureDate: "2025-12-15",
		Passengers: 10, CabinClass: CabinEconomy,
	}
	with := func(modify func(*SearchCriteria)) SearchCriteria {
		c := full
		modify(&c)
		return c
	}

	tests := []struct {
		name     string
		criteria SearchCriteria
		want     bool
	}{
		{"all fields", full, true},
		{"no criteria", SearchCriteria{}, true},
		{"origin only", SearchCriteria{Origin: "CGK"}, true},
		{"destination only", SearchCriteria{Destination: "DPS"}, true},
		{"date only", SearchCriteria{DepartureDate: "2025-12-15"}, true},
		{"origin and destination", SearchCriteria{Origin: "CGK", Destination: "DPS"}, true},
		{"lowercase airports", with(func(c *SearchCriteria) { c.Origin, c.Destination = "cgk", "dps" }), true},
		{"round trip outbound", with(func(c *SearchCriteria) { c.ReturnDate = "2025-12-20" }), true},
		{"other origin", SearchCriteria{Origin: "SUB"}, false},
		{"other destination", SearchCriteria{Destination: "SUB"}, false},
		{"UTC date", SearchCriteria{DepartureDate: "2025-12-14"}, false},
		{"other cabin", with(func(c *SearchCriteria) { c.CabinClass = CabinBusiness }), false},
		{"not enough seats", with(func(c *SearchCriteria) { c.Passengers = 11 }), false},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := tt.criteria.Matches(flight); got != tt.want {
				t.Errorf("got %t, want %t", got, tt.want)
			}
		})
	}
}

func TestMatchesReturnFlight(t *testing.T) {
	depart := time.Date(2025, 12, 20, 0, 30, 0, 0, time.FixedZone("WITA", 8*60*60))
	flight := Flight{
		Departure:      NewEndpoint("DPS", depart),
		Arrival:        NewEndpoint("CGK", depart.Add(2*time.Hour)),
		AvailableSeats: 2,
		CabinClass:     CabinEconomy,
	}
	roundTrip := SearchCriteria{
		Origin: "CGK", Destination: "DPS", DepartureDate: "2025-12-15", ReturnDate: "2025-12-20",
		Passengers: 2, CabinClass: CabinEconomy,
	}
	oneWay, otherDate, tooMany, otherCabin := roundTrip, roundTrip, roundTrip, roundTrip
	oneWay.ReturnDate = ""
	otherDate.ReturnDate = "2025-12-21"
	tooMany.Passengers = 3
	otherCabin.CabinClass = CabinBusiness

	tests := []struct {
		name     string
		criteria SearchCriteria
		want     bool
	}{
		{"round trip", roundTrip, true},
		{"one way", oneWay, false},
		{"other return date", otherDate, false},
		{"not enough seats", tooMany, false},
		{"other cabin", otherCabin, false},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := tt.criteria.Matches(flight); got != tt.want {
				t.Errorf("got %t, want %t", got, tt.want)
			}
		})
	}
	if roundTrip.CacheKey() == oneWay.CacheKey() {
		t.Error("one way and round trip must not share a cache key")
	}
}

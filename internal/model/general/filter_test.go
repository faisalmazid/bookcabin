package general

import (
	"testing"
	"time"
)

func TestFilterMatches(t *testing.T) {
	depart := time.Date(2025, 12, 15, 23, 30, 0, 0, time.FixedZone("WIB", 7*60*60))
	arrive := time.Date(2025, 12, 16, 2, 15, 0, 0, time.FixedZone("WITA", 8*60*60))
	flight := Flight{
		Airline:   Airline{Name: "Garuda Indonesia", Code: "GA"},
		Departure: NewEndpoint("CGK", depart),
		Arrival:   NewEndpoint("DPS", arrive),
		Duration:  NewDuration(arrive.Sub(depart)),
		Stops:     1,
		Price:     Price{Amount: 1000, Currency: CurrencyIDR},
	}
	stops := func(n int) *int { return &n }

	tests := []struct {
		name   string
		filter Filter
		want   bool
	}{
		{"empty", Filter{}, true},
		{"price at both limits", Filter{MinPrice: 1000, MaxPrice: 1000}, true},
		{"below min price", Filter{MinPrice: 1001}, false},
		{"above max price", Filter{MaxPrice: 999}, false},
		{"one stop allowed", Filter{MaxStops: stops(1)}, true},
		{"direct only", Filter{MaxStops: stops(0)}, false},
		{"duration at limit", Filter{MaxDurationMinutes: 105}, true},
		{"too long", Filter{MaxDurationMinutes: 104}, false},
		{"airline code", Filter{Airlines: []string{"JT", "ga"}}, true},
		{"airline name", Filter{Airlines: []string{"garuda indonesia"}}, true},
		{"other airline", Filter{Airlines: []string{"JT"}}, false},
		{"departs in range", Filter{DepartureTime: TimeRange{"23:30", "23:59"}}, true},
		{"departs too early", Filter{DepartureTime: TimeRange{From: "23:31"}}, false},
		{"departs too late", Filter{DepartureTime: TimeRange{To: "23:29"}}, false},
		{"departs in overnight range", Filter{DepartureTime: TimeRange{"22:00", "05:00"}}, true},
		{"departs outside overnight range", Filter{DepartureTime: TimeRange{"23:45", "05:00"}}, false},
		{"arrives in local range", Filter{ArrivalTime: TimeRange{"02:00", "02:15"}}, true},
		{"arrives in overnight range", Filter{ArrivalTime: TimeRange{"22:00", "05:00"}}, true},
		{"arrives outside range", Filter{ArrivalTime: TimeRange{"03:00", "05:00"}}, false},
		{"one of two fails", Filter{MaxPrice: 1000, MaxStops: stops(0)}, false},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := tt.filter.Matches(flight); got != tt.want {
				t.Errorf("got %t, want %t", got, tt.want)
			}
		})
	}
}

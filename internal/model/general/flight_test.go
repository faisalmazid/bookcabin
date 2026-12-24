package general

import (
	"strings"
	"testing"
	"time"
)

func TestValidate(t *testing.T) {
	depart := time.Date(2025, 12, 15, 10, 0, 0, 0, time.UTC)
	tests := []struct {
		name    string
		modify  func(*Flight)
		wantErr string
	}{
		{"only required fields", func(*Flight) {}, ""},
		{"no flight number", func(f *Flight) { f.FlightNumber = "" }, "flight number"},
		{"no departure airport", func(f *Flight) { f.Departure.Airport = "" }, "departure airport"},
		{"no arrival airport", func(f *Flight) { f.Arrival.Airport = "" }, "arrival airport"},
		{"zero price", func(f *Flight) { f.Price.Amount = 0 }, "price"},
		{"no currency", func(f *Flight) { f.Price.Currency = "" }, "currency"},
		{"other currency", func(f *Flight) { f.Price.Currency = "USD" }, "currency"},
		{"no cabin class", func(f *Flight) { f.CabinClass = "" }, "cabin class"},
		{"unknown cabin class", func(f *Flight) { f.CabinClass = "vip" }, "cabin class"},
		{"arrives at departure time", func(f *Flight) { f.Arrival.Datetime = depart }, "not after departure"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			f := Flight{
				FlightNumber: "GA1",
				Departure:    Endpoint{Airport: "CGK", Datetime: depart},
				Arrival:      Endpoint{Airport: "DPS", Datetime: depart.Add(time.Hour)},
				Price:        Price{Amount: 1, Currency: CurrencyIDR},
				CabinClass:   CabinEconomy,
			}
			tt.modify(&f)

			err := f.Validate()
			if tt.wantErr == "" {
				if err != nil {
					t.Errorf("got %v, want no error", err)
				}
				return
			}
			if err == nil || !strings.Contains(err.Error(), tt.wantErr) {
				t.Errorf("got %v, want an error containing %q", err, tt.wantErr)
			}
		})
	}
}

func TestNewPrice(t *testing.T) {
	tests := []struct {
		amount   int64
		currency string
		want     string
	}{
		{500, CurrencyIDR, "Rp500"},
		{1000, CurrencyIDR, "Rp1.000"},
		{485000, CurrencyIDR, "Rp485.000"},
		{1250000, CurrencyIDR, "Rp1.250.000"},
		{1234567890, CurrencyIDR, "Rp1.234.567.890"},
		{100, "USD", ""},
	}
	for _, tt := range tests {
		got := NewPrice(tt.amount, tt.currency)
		if want := (Price{tt.amount, tt.currency, tt.want}); got != want {
			t.Errorf("got %+v, want %+v", got, want)
		}
	}
}

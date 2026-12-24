package normalize

import (
	"testing"

	modelAirasia "github.com/faisalmazid/bookcabin/internal/model/airasia"
	modelBatikAir "github.com/faisalmazid/bookcabin/internal/model/batik_air"
	modelGarudaIndonesia "github.com/faisalmazid/bookcabin/internal/model/garuda_indonesia"
	modelGeneral "github.com/faisalmazid/bookcabin/internal/model/general"
	modelLionAir "github.com/faisalmazid/bookcabin/internal/model/lion_air"
)

func testRejects[F any](
	t *testing.T,
	valid func() F,
	normalize func(F) (modelGeneral.Flight, error),
	tests map[string]func(*F),
) {
	t.Helper()
	if _, err := normalize(valid()); err != nil {
		t.Fatalf("valid flight rejected: %v", err)
	}
	for name, modify := range tests {
		t.Run(name, func(t *testing.T) {
			f := valid()
			modify(&f)
			if _, err := normalize(f); err == nil {
				t.Error("expected an error")
			}
		})
	}
}

func TestNormalizeGarudaIndonesiaRejectsInvalid(t *testing.T) {
	type flight = modelGarudaIndonesia.Flight
	testRejects(t, func() (f flight) {
		f.FlightID = "GA1"
		f.Price.Amount, f.Price.Currency = 1, "IDR"
		f.FareClass = "economy"
		f.Departure.Airport, f.Arrival.Airport = "CGK", "DPS"
		f.Departure.Time = "2025-12-15T10:00:00+07:00"
		f.Arrival.Time = "2025-12-15T12:00:00+08:00"
		return f
	}, GarudaIndonesia, map[string]func(*flight){
		"missing number": func(f *flight) { f.FlightID = "" },
		"zero price":     func(f *flight) { f.Price.Amount = 0 },
		"bad departure":  func(f *flight) { f.Departure.Time = "x" },
		"bad arrival":    func(f *flight) { f.Arrival.Time = "" },
		"arrives before": func(f *flight) { f.Arrival.Time = "2025-12-15T10:30:00+08:00" },
	})
}

func TestNormalizeLionAirRejectsInvalid(t *testing.T) {
	type flight = modelLionAir.Flight
	testRejects(t, func() (f flight) {
		f.ID = "JT1"
		f.Pricing.Total, f.Pricing.Currency, f.Pricing.FareType = 1, "IDR", "ECONOMY"
		f.Route.From.Code, f.Route.To.Code = "CGK", "DPS"
		f.Schedule.Departure, f.Schedule.DepartureTimezone = "2025-12-15T10:00:00", "Asia/Jakarta"
		f.Schedule.Arrival, f.Schedule.ArrivalTimezone = "2025-12-15T12:00:00", "Asia/Makassar"
		return f
	}, LionAir, map[string]func(*flight){
		"missing number":   func(f *flight) { f.ID = "" },
		"zero price":       func(f *flight) { f.Pricing.Total = 0 },
		"bad departure":    func(f *flight) { f.Schedule.Departure = "x" },
		"unknown timezone": func(f *flight) { f.Schedule.DepartureTimezone = "Asia/Nowhere" },
		"missing timezone": func(f *flight) { f.Schedule.ArrivalTimezone = "" },
		"arrives before":   func(f *flight) { f.Schedule.Arrival = "2025-12-15T10:30:00" },
	})
}

func TestNormalizeBatikAirRejectsInvalid(t *testing.T) {
	type flight = modelBatikAir.Flight
	testRejects(t, func() (f flight) {
		f.FlightNumber = "ID1"
		f.Fare.TotalPrice, f.Fare.CurrencyCode, f.Fare.Class = 1, "IDR", "Y"
		f.Origin, f.Destination = "CGK", "DPS"
		f.DepartureDateTime = "2025-12-15T10:00:00+0700"
		f.ArrivalDateTime = "2025-12-15T12:00:00+0800"
		return f
	}, BatikAir, map[string]func(*flight){
		"missing number": func(f *flight) { f.FlightNumber = "" },
		"zero price":     func(f *flight) { f.Fare.TotalPrice = 0 },
		"unknown class":  func(f *flight) { f.Fare.Class = "?" },
		"bad departure":  func(f *flight) { f.DepartureDateTime = "x" },
		"bad arrival":    func(f *flight) { f.ArrivalDateTime = "" },
		"arrives before": func(f *flight) { f.ArrivalDateTime = "2025-12-15T10:30:00+0800" },
	})
}

func TestNormalizeAirAsiaRejectsInvalid(t *testing.T) {
	type flight = modelAirasia.Flight
	testRejects(t, func() (f flight) {
		f.FlightCode = "QZ1"
		f.PriceIDR, f.CabinClass = 1, "economy"
		f.FromAirport, f.ToAirport = "CGK", "DPS"
		f.DepartTime = "2025-12-15T10:00:00+07:00"
		f.ArriveTime = "2025-12-15T12:00:00+08:00"
		return f
	}, AirAsia, map[string]func(*flight){
		"missing number": func(f *flight) { f.FlightCode = "" },
		"zero price":     func(f *flight) { f.PriceIDR = 0 },
		"bad departure":  func(f *flight) { f.DepartTime = "x" },
		"bad arrival":    func(f *flight) { f.ArriveTime = "" },
		"arrives before": func(f *flight) { f.ArriveTime = "2025-12-15T10:30:00+08:00" },
	})
}

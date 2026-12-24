package normalize

import (
	"strings"
	"testing"
	"time"

	modelAirasia "github.com/faisalmazid/bookcabin/internal/model/airasia"
	modelBatikAir "github.com/faisalmazid/bookcabin/internal/model/batik_air"
	modelGarudaIndonesia "github.com/faisalmazid/bookcabin/internal/model/garuda_indonesia"
	modelGeneral "github.com/faisalmazid/bookcabin/internal/model/general"
	modelLionAir "github.com/faisalmazid/bookcabin/internal/model/lion_air"
)

type localTime struct {
	airport, value, offset, timezone string
}

func wib(airport, value string) localTime {
	return localTime{airport, value, "+07:00", "Asia/Jakarta"}
}

func wita(airport, value string) localTime {
	return localTime{airport, value, "+08:00", "Asia/Makassar"}
}

func wit(airport, value string) localTime {
	return localTime{airport, value, "+09:00", "Asia/Jayapura"}
}

var normalizers = map[string]func(depart, arrive localTime) (modelGeneral.Flight, error){
	modelGarudaIndonesia.Name: func(depart, arrive localTime) (modelGeneral.Flight, error) {
		f := modelGarudaIndonesia.Flight{FlightID: "GA1", FareClass: "economy"}
		f.Price.Amount, f.Price.Currency = 1, "IDR"
		f.Departure = modelGarudaIndonesia.Endpoint{Airport: depart.airport, Time: depart.value + depart.offset}
		f.Arrival = modelGarudaIndonesia.Endpoint{Airport: arrive.airport, Time: arrive.value + arrive.offset}
		return GarudaIndonesia(f)
	},
	modelLionAir.Name: func(depart, arrive localTime) (modelGeneral.Flight, error) {
		f := modelLionAir.Flight{ID: "JT1"}
		f.Pricing.Total, f.Pricing.Currency, f.Pricing.FareType = 1, "IDR", "ECONOMY"
		f.Route.From.Code, f.Route.To.Code = depart.airport, arrive.airport
		f.Schedule.Departure, f.Schedule.DepartureTimezone = depart.value, depart.timezone
		f.Schedule.Arrival, f.Schedule.ArrivalTimezone = arrive.value, arrive.timezone
		return LionAir(f)
	},
	modelBatikAir.Name: func(depart, arrive localTime) (modelGeneral.Flight, error) {
		f := modelBatikAir.Flight{FlightNumber: "ID1", Origin: depart.airport, Destination: arrive.airport}
		f.Fare.TotalPrice, f.Fare.CurrencyCode, f.Fare.Class = 1, "IDR", "Y"
		f.DepartureDateTime = depart.value + strings.Replace(depart.offset, ":", "", 1)
		f.ArrivalDateTime = arrive.value + strings.Replace(arrive.offset, ":", "", 1)
		return BatikAir(f)
	},
	modelAirasia.Name: func(depart, arrive localTime) (modelGeneral.Flight, error) {
		return AirAsia(modelAirasia.Flight{
			FlightCode: "QZ1", PriceIDR: 1, CabinClass: "economy",
			FromAirport: depart.airport, DepartTime: depart.value + depart.offset,
			ToAirport: arrive.airport, ArriveTime: arrive.value + arrive.offset,
		})
	},
}

func TestTimezones(t *testing.T) {
	tests := []struct {
		name           string
		depart, arrive localTime
		wantMinutes    int
	}{
		{"WIB to WITA", wib("CGK", "2025-12-15T19:30:00"), wita("DPS", "2025-12-15T22:10:00"), 100},
		{"WIB to WIT", wib("CGK", "2025-12-15T10:00:00"), wit("DJJ", "2025-12-15T17:15:00"), 315},
		{"WITA to WIT", wita("UPG", "2025-12-15T10:00:00"), wit("DJJ", "2025-12-15T14:20:00"), 200},
		{"WIT to WIB past midnight in WIT", wit("DJJ", "2025-12-15T19:00:00"), wib("CGK", "2025-12-15T22:15:00"), 315},
		{"arrival clock before departure clock", wita("DPS", "2025-12-15T10:00:00"), wib("SUB", "2025-12-15T09:55:00"), 55},
	}
	for provider, normalize := range normalizers {
		for _, tt := range tests {
			t.Run(provider+"/"+tt.name, func(t *testing.T) {
				f, err := normalize(tt.depart, tt.arrive)
				if err != nil {
					t.Fatal(err)
				}
				if f.Duration.TotalMinutes != tt.wantMinutes {
					t.Errorf("got %d minutes, want %d", f.Duration.TotalMinutes, tt.wantMinutes)
				}
				if got := f.Arrival.Timestamp - f.Departure.Timestamp; got != int64(tt.wantMinutes*60) {
					t.Errorf("timestamps differ by %d seconds, want %d", got, tt.wantMinutes*60)
				}
				for _, side := range []struct {
					got  modelGeneral.Endpoint
					want localTime
				}{{f.Departure, tt.depart}, {f.Arrival, tt.arrive}} {
					if got, want := side.got.Datetime.Format(time.RFC3339), side.want.value+side.want.offset; got != want {
						t.Errorf("got local time %s, want %s", got, want)
					}
				}
			})
		}
	}
}

package normalize

import (
	"fmt"
	"strings"
	"time"
	_ "time/tzdata"

	modelGeneral "github.com/faisalmazid/bookcabin/internal/model/general"
	modelLionAir "github.com/faisalmazid/bookcabin/internal/model/lion_air"
)

func LionAir(f modelLionAir.Flight) (modelGeneral.Flight, error) {
	depart, err := parseLocalTime(f.Schedule.Departure, f.Schedule.DepartureTimezone)
	if err != nil {
		return modelGeneral.Flight{}, fmt.Errorf("parse departure time: %w", err)
	}
	arrive, err := parseLocalTime(f.Schedule.Arrival, f.Schedule.ArrivalTimezone)
	if err != nil {
		return modelGeneral.Flight{}, fmt.Errorf("parse arrival time: %w", err)
	}

	flight := modelGeneral.Flight{
		ID:             f.ID + "_" + strings.ReplaceAll(modelLionAir.Name, " ", ""),
		Provider:       modelLionAir.Name,
		Airline:        modelGeneral.Airline{Name: modelLionAir.Name, Code: modelLionAir.Code},
		FlightNumber:   f.ID,
		Departure:      modelGeneral.NewEndpoint(f.Route.From.Code, depart),
		Arrival:        modelGeneral.NewEndpoint(f.Route.To.Code, arrive),
		Duration:       modelGeneral.NewDuration(arrive.Sub(depart)),
		Stops:          countLionAirStops(f),
		Price:          modelGeneral.NewPrice(f.Pricing.Total, f.Pricing.Currency),
		AvailableSeats: f.SeatsLeft,
		CabinClass:     modelGeneral.CabinClass(strings.ToLower(f.Pricing.FareType)),
		Amenities:      listLionAirAmenities(f),
		Baggage: modelGeneral.Baggage{
			CarryOn: f.Services.BaggageAllowance.Cabin,
			Checked: f.Services.BaggageAllowance.Hold,
		},
	}
	if f.PlaneType != "" {
		flight.Aircraft = &f.PlaneType
	}
	if err := flight.Validate(); err != nil {
		return modelGeneral.Flight{}, err
	}
	return flight, nil
}

func parseLocalTime(value, timezone string) (time.Time, error) {
	if timezone == "" {
		return time.Time{}, fmt.Errorf("missing timezone for %q", value)
	}
	loc, err := time.LoadLocation(timezone)
	if err != nil {
		return time.Time{}, err
	}
	return time.ParseInLocation(modelLionAir.TimeLayout, value, loc)
}

func countLionAirStops(f modelLionAir.Flight) int {
	if f.IsDirect {
		return 0
	}
	return max(1, f.StopCount, len(f.Layovers))
}

func listLionAirAmenities(f modelLionAir.Flight) []string {
	amenities := []string{}
	if f.Services.WifiAvailable {
		amenities = append(amenities, "wifi")
	}
	if f.Services.MealsIncluded {
		amenities = append(amenities, "meal")
	}
	return amenities
}

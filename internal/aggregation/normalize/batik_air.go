package normalize

import (
	"fmt"
	"strings"
	"time"

	modelBatikAir "github.com/faisalmazid/bookcabin/internal/model/batik_air"
	modelGeneral "github.com/faisalmazid/bookcabin/internal/model/general"
)

func BatikAir(f modelBatikAir.Flight) (modelGeneral.Flight, error) {
	depart, err := time.Parse(modelBatikAir.TimeLayout, f.DepartureDateTime)
	if err != nil {
		return modelGeneral.Flight{}, fmt.Errorf("parse departure time: %w", err)
	}
	arrive, err := time.Parse(modelBatikAir.TimeLayout, f.ArrivalDateTime)
	if err != nil {
		return modelGeneral.Flight{}, fmt.Errorf("parse arrival time: %w", err)
	}
	cabin, ok := modelBatikAir.CabinByClass[strings.ToUpper(f.Fare.Class)]
	if !ok {
		return modelGeneral.Flight{}, fmt.Errorf("unknown fare class %q", f.Fare.Class)
	}

	flight := modelGeneral.Flight{
		ID:             f.FlightNumber + "_" + strings.ReplaceAll(modelBatikAir.Name, " ", ""),
		Provider:       modelBatikAir.Name,
		Airline:        modelGeneral.Airline{Name: modelBatikAir.Name, Code: modelBatikAir.Code},
		FlightNumber:   f.FlightNumber,
		Departure:      modelGeneral.NewEndpoint(f.Origin, depart),
		Arrival:        modelGeneral.NewEndpoint(f.Destination, arrive),
		Duration:       modelGeneral.NewDuration(arrive.Sub(depart)),
		Stops:          max(f.NumberOfStops, len(f.Connections)),
		Price:          modelGeneral.NewPrice(f.Fare.TotalPrice, f.Fare.CurrencyCode),
		AvailableSeats: f.SeatsAvailable,
		CabinClass:     cabin,
		Amenities:      normalizeBatikAirAmenities(f.OnboardServices),
		Baggage:        parseBatikAirBaggage(f.BaggageInfo),
	}
	if f.AircraftModel != "" {
		flight.Aircraft = &f.AircraftModel
	}
	if err := flight.Validate(); err != nil {
		return modelGeneral.Flight{}, err
	}
	return flight, nil
}

func normalizeBatikAirAmenities(services []string) []string {
	amenities := make([]string, 0, len(services))
	for _, s := range services {
		amenities = append(amenities, strings.ToLower(s))
	}
	return amenities
}

func parseBatikAirBaggage(note string) modelGeneral.Baggage {
	carryOn, checked, _ := strings.Cut(note, ",")
	return modelGeneral.Baggage{
		CarryOn: strings.TrimSuffix(strings.TrimSpace(carryOn), " cabin"),
		Checked: strings.TrimSuffix(strings.TrimSpace(checked), " checked"),
	}
}

package normalize

import (
	"fmt"
	"strings"
	"time"

	modelAirasia "github.com/faisalmazid/bookcabin/internal/model/airasia"
	modelGeneral "github.com/faisalmazid/bookcabin/internal/model/general"
)

func AirAsia(f modelAirasia.Flight) (modelGeneral.Flight, error) {
	depart, err := time.Parse(time.RFC3339, f.DepartTime)
	if err != nil {
		return modelGeneral.Flight{}, fmt.Errorf("parse departure time: %w", err)
	}
	arrive, err := time.Parse(time.RFC3339, f.ArriveTime)
	if err != nil {
		return modelGeneral.Flight{}, fmt.Errorf("parse arrival time: %w", err)
	}

	flight := modelGeneral.Flight{
		ID:             f.FlightCode + "_" + modelAirasia.Name,
		Provider:       modelAirasia.Name,
		Airline:        modelGeneral.Airline{Name: modelAirasia.Name, Code: modelAirasia.Code},
		FlightNumber:   f.FlightCode,
		Departure:      modelGeneral.NewEndpoint(f.FromAirport, depart),
		Arrival:        modelGeneral.NewEndpoint(f.ToAirport, arrive),
		Duration:       modelGeneral.NewDuration(arrive.Sub(depart)),
		Stops:          countAirAsiaStops(f),
		Price:          modelGeneral.NewPrice(f.PriceIDR, modelGeneral.CurrencyIDR),
		AvailableSeats: f.Seats,
		CabinClass:     modelGeneral.CabinClass(strings.ToLower(f.CabinClass)),
		Amenities:      []string{},
		Baggage:        parseAirAsiaBaggage(f.BaggageNote),
	}
	if err := flight.Validate(); err != nil {
		return modelGeneral.Flight{}, err
	}
	return flight, nil
}

func countAirAsiaStops(f modelAirasia.Flight) int {
	if f.DirectFlight {
		return 0
	}

	return max(1, len(f.Stops))
}

func parseAirAsiaBaggage(note string) modelGeneral.Baggage {
	carryOn, checked, _ := strings.Cut(note, ",")
	checked = strings.TrimSpace(checked)
	if strings.EqualFold(checked, "checked bags additional fee") {
		checked = "Additional fee"
	}
	return modelGeneral.Baggage{CarryOn: strings.TrimSpace(carryOn), Checked: checked}
}

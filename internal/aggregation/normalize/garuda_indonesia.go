package normalize

import (
	"fmt"
	"strings"
	"time"

	modelGarudaIndonesia "github.com/faisalmazid/bookcabin/internal/model/garuda_indonesia"
	modelGeneral "github.com/faisalmazid/bookcabin/internal/model/general"
)

func GarudaIndonesia(f modelGarudaIndonesia.Flight) (modelGeneral.Flight, error) {
	from, to, stops := f.Departure, f.Arrival, f.Stops
	if n := len(f.Segments); n > 0 {
		from, to = f.Segments[0].Departure, f.Segments[n-1].Arrival
		stops = max(stops, n-1)
	}

	depart, err := time.Parse(time.RFC3339, from.Time)
	if err != nil {
		return modelGeneral.Flight{}, fmt.Errorf("parse departure time: %w", err)
	}
	arrive, err := time.Parse(time.RFC3339, to.Time)
	if err != nil {
		return modelGeneral.Flight{}, fmt.Errorf("parse arrival time: %w", err)
	}

	flight := modelGeneral.Flight{
		ID:             f.FlightID + "_" + strings.ReplaceAll(modelGarudaIndonesia.Name, " ", ""),
		Provider:       modelGarudaIndonesia.Name,
		Airline:        modelGeneral.Airline{Name: modelGarudaIndonesia.Name, Code: modelGarudaIndonesia.Code},
		FlightNumber:   f.FlightID,
		Departure:      modelGeneral.NewEndpoint(from.Airport, depart),
		Arrival:        modelGeneral.NewEndpoint(to.Airport, arrive),
		Duration:       modelGeneral.NewDuration(arrive.Sub(depart)),
		Stops:          stops,
		Price:          modelGeneral.NewPrice(f.Price.Amount, f.Price.Currency),
		AvailableSeats: f.AvailableSeats,
		CabinClass:     modelGeneral.CabinClass(strings.ToLower(f.FareClass)),
		Amenities:      append([]string{}, f.Amenities...),
		Baggage: modelGeneral.Baggage{
			CarryOn: formatPieces(f.Baggage.CarryOn),
			Checked: formatPieces(f.Baggage.Checked),
		},
	}
	if f.Aircraft != "" {
		flight.Aircraft = &f.Aircraft
	}
	if err := flight.Validate(); err != nil {
		return modelGeneral.Flight{}, err
	}
	return flight, nil
}

func formatPieces(n *int) string {
	switch {
	case n == nil:
		return ""
	case *n == 1:
		return "1 piece"
	default:
		return fmt.Sprintf("%d pieces", *n)
	}
}

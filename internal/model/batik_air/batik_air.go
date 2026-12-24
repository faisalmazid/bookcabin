package batikair

import modelGeneral "github.com/faisalmazid/bookcabin/internal/model/general"

const (
	Name = "Batik Air"
	Code = "ID"

	TimeLayout = "2006-01-02T15:04:05-0700"
)

var CabinByClass = map[string]modelGeneral.CabinClass{
	"Y": modelGeneral.CabinEconomy,
	"W": modelGeneral.CabinPremiumEconomy,
	"C": modelGeneral.CabinBusiness,
	"J": modelGeneral.CabinBusiness,
	"F": modelGeneral.CabinFirst,
}

type Response struct {
	Code    int      `json:"code"`
	Message string   `json:"message"`
	Results []Flight `json:"results"`
}

type Flight struct {
	FlightNumber      string `json:"flightNumber"`
	AirlineName       string `json:"airlineName"`
	AirlineIATA       string `json:"airlineIATA"`
	Origin            string `json:"origin"`
	Destination       string `json:"destination"`
	DepartureDateTime string `json:"departureDateTime"`
	ArrivalDateTime   string `json:"arrivalDateTime"`
	TravelTime        string `json:"travelTime"`
	NumberOfStops     int    `json:"numberOfStops"`
	Connections       []struct {
		StopAirport  string `json:"stopAirport"`
		StopDuration string `json:"stopDuration"`
	} `json:"connections"`
	Fare struct {
		BasePrice    int64  `json:"basePrice"`
		Taxes        int64  `json:"taxes"`
		TotalPrice   int64  `json:"totalPrice"`
		CurrencyCode string `json:"currencyCode"`
		Class        string `json:"class"`
	} `json:"fare"`
	SeatsAvailable  int      `json:"seatsAvailable"`
	AircraftModel   string   `json:"aircraftModel"`
	BaggageInfo     string   `json:"baggageInfo"`
	OnboardServices []string `json:"onboardServices"`
}

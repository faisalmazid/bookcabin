package garudaindonesia

const (
	Name = "Garuda Indonesia"
	Code = "GA"
)

type Response struct {
	Status  string   `json:"status"`
	Flights []Flight `json:"flights"`
}

type Flight struct {
	FlightID        string   `json:"flight_id"`
	Airline         string   `json:"airline"`
	AirlineCode     string   `json:"airline_code"`
	Departure       Endpoint `json:"departure"`
	Arrival         Endpoint `json:"arrival"`
	DurationMinutes int      `json:"duration_minutes"`
	Stops           int      `json:"stops"`
	Aircraft        string   `json:"aircraft"`
	Price           struct {
		Amount   int64  `json:"amount"`
		Currency string `json:"currency"`
	} `json:"price"`
	Segments       []Segment `json:"segments"`
	AvailableSeats int       `json:"available_seats"`
	FareClass      string    `json:"fare_class"`
	Baggage        struct {
		CarryOn *int `json:"carry_on"`
		Checked *int `json:"checked"`
	} `json:"baggage"`
	Amenities []string `json:"amenities"`
}

type Endpoint struct {
	Airport  string `json:"airport"`
	City     string `json:"city"`
	Time     string `json:"time"`
	Terminal string `json:"terminal"`
}

type Segment struct {
	FlightNumber    string   `json:"flight_number"`
	Departure       Endpoint `json:"departure"`
	Arrival         Endpoint `json:"arrival"`
	DurationMinutes int      `json:"duration_minutes"`
	LayoverMinutes  int      `json:"layover_minutes"`
}

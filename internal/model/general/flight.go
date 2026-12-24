package general

import (
	"errors"
	"fmt"
	"strconv"
	"time"
)

type CabinClass string

const (
	CabinEconomy        CabinClass = "economy"
	CabinPremiumEconomy CabinClass = "premium_economy"
	CabinBusiness       CabinClass = "business"
	CabinFirst          CabinClass = "first"
)

func (c CabinClass) IsValid() bool {
	switch c {
	case CabinEconomy, CabinPremiumEconomy, CabinBusiness, CabinFirst:
		return true
	}
	return false
}

type Flight struct {
	ID             string     `json:"id"`
	Provider       string     `json:"provider"`
	Airline        Airline    `json:"airline"`
	FlightNumber   string     `json:"flight_number"`
	Departure      Endpoint   `json:"departure"`
	Arrival        Endpoint   `json:"arrival"`
	Duration       Duration   `json:"duration"`
	Stops          int        `json:"stops"`
	Price          Price      `json:"price"`
	AvailableSeats int        `json:"available_seats"`
	CabinClass     CabinClass `json:"cabin_class"`
	Aircraft       *string    `json:"aircraft"`
	Amenities      []string   `json:"amenities"`
	Baggage        Baggage    `json:"baggage"`
}

type Airline struct {
	Name string `json:"name"`
	Code string `json:"code"`
}

type Endpoint struct {
	Airport   string    `json:"airport"`
	City      string    `json:"city"`
	Datetime  time.Time `json:"datetime"`
	Timestamp int64     `json:"timestamp"`
}

func NewEndpoint(airport string, t time.Time) Endpoint {
	return Endpoint{
		Airport:   airport,
		City:      AirportCities[airport],
		Datetime:  t,
		Timestamp: t.Unix(),
	}
}

type Duration struct {
	TotalMinutes int    `json:"total_minutes"`
	Formatted    string `json:"formatted"`
}

func NewDuration(d time.Duration) Duration {
	m := int(d.Minutes())
	return Duration{
		TotalMinutes: m,
		Formatted:    fmt.Sprintf("%dh %dm", m/60, m%60),
	}
}

const CurrencyIDR = "IDR"

type Price struct {
	Amount    int64  `json:"amount"`
	Currency  string `json:"currency"`
	Formatted string `json:"formatted"`
}

func NewPrice(amount int64, currency string) Price {
	price := Price{Amount: amount, Currency: currency}
	if currency == CurrencyIDR {
		price.Formatted = formatIDR(amount)
	}
	return price
}

func formatIDR(amount int64) string {
	formatted := strconv.FormatInt(amount, 10)
	for i := len(formatted) - 3; i > 0; i -= 3 {
		formatted = formatted[:i] + "." + formatted[i:]
	}
	return "Rp" + formatted
}

type Baggage struct {
	CarryOn string `json:"carry_on"`
	Checked string `json:"checked"`
}

func (f Flight) Validate() error {
	if f.FlightNumber == "" {
		return errors.New("missing flight number")
	}
	if f.Departure.Airport == "" {
		return errors.New("missing departure airport")
	}
	if f.Arrival.Airport == "" {
		return errors.New("missing arrival airport")
	}
	if f.Price.Amount <= 0 {
		return fmt.Errorf("invalid price %d", f.Price.Amount)
	}
	if f.Price.Currency != CurrencyIDR {
		return fmt.Errorf("unsupported currency %q", f.Price.Currency)
	}
	if !f.CabinClass.IsValid() {
		return fmt.Errorf("unknown cabin class %q", f.CabinClass)
	}
	if !f.Arrival.Datetime.After(f.Departure.Datetime) {
		return fmt.Errorf("arrival %s is not after departure %s",
			f.Arrival.Datetime.Format(time.RFC3339), f.Departure.Datetime.Format(time.RFC3339))
	}
	return nil
}

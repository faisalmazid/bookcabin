package aggregation

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"log/slog"
	"os"
	"slices"
	"testing"
	"testing/synctest"
	"time"

	"github.com/faisalmazid/bookcabin/internal/config"
	modelAirasia "github.com/faisalmazid/bookcabin/internal/model/airasia"
	modelBatikAir "github.com/faisalmazid/bookcabin/internal/model/batik_air"
	modelGarudaIndonesia "github.com/faisalmazid/bookcabin/internal/model/garuda_indonesia"
	modelGeneral "github.com/faisalmazid/bookcabin/internal/model/general"
	modelLionAir "github.com/faisalmazid/bookcabin/internal/model/lion_air"
)

const providerTimeout = 2 * time.Second

var errProvider = errors.New("provider failed")

type stubRepo[C, F any] struct {
	flights []F
	err     error
	delay   time.Duration
	calls   int
}

func (s *stubRepo[C, F]) Search(ctx context.Context, _ C) ([]F, error) {
	s.calls++
	select {
	case <-ctx.Done():
		return nil, ctx.Err()
	case <-time.After(s.delay):
		return s.flights, s.err
	}
}

func (s *stubRepo[C, F]) SearchWithCache(context.Context, C) ([]F, error) {
	panic("the aggregation must not use the cache of a repo")
}

type stubs struct {
	garuda  stubRepo[modelGarudaIndonesia.SearchCriteria, modelGarudaIndonesia.Flight]
	lion    stubRepo[modelLionAir.SearchCriteria, modelLionAir.Flight]
	batik   stubRepo[modelBatikAir.SearchCriteria, modelBatikAir.Flight]
	airasia stubRepo[modelAirasia.SearchCriteria, modelAirasia.Flight]
}

func (s *stubs) aggregation() AggregationInterface {
	return New(slog.New(slog.DiscardHandler), config.AggregationConfig{
		ProviderTimeout: providerTimeout,
		Cache:           config.CacheConfig{Size: 10, TTL: time.Minute},
	},
		&s.garuda, &s.lion, &s.batik, &s.airasia)
}

func load[R any](t *testing.T, provider string) R {
	t.Helper()
	data, err := os.ReadFile(fmt.Sprintf("../mock/%s_search_response.json", provider))
	if err != nil {
		t.Fatal(err)
	}
	var resp R
	if err := json.Unmarshal(data, &resp); err != nil {
		t.Fatal(err)
	}
	return resp
}

func newStubs(t *testing.T) *stubs {
	s := &stubs{}
	s.garuda.flights = load[modelGarudaIndonesia.Response](t, "garuda_indonesia").Flights
	s.lion.flights = load[modelLionAir.Response](t, "lion_air").Data.AvailableFlights
	s.batik.flights = load[modelBatikAir.Response](t, "batik_air").Results
	s.airasia.flights = load[modelAirasia.Response](t, "airasia").Flights
	return s
}

func validCriteria() modelGeneral.SearchCriteria {
	return modelGeneral.SearchCriteria{
		Origin: "CGK", Destination: "DPS", DepartureDate: "2025-12-15",
		Passengers: 1, CabinClass: modelGeneral.CabinEconomy,
	}
}

func summarize(f modelGeneral.Flight) string {
	aircraft := "-"
	if f.Aircraft != nil {
		aircraft = *f.Aircraft
	}
	return fmt.Sprintf("%s %s>%s %s>%s %dm stops=%d %s%d seats=%d %s [%s] %v cabin=%s hold=%s",
		f.ID, f.Departure.Airport, f.Arrival.Airport,
		f.Departure.Datetime.Format(time.RFC3339), f.Arrival.Datetime.Format(time.RFC3339),
		f.Duration.TotalMinutes, f.Stops, f.Price.Currency, f.Price.Amount, f.AvailableSeats,
		f.CabinClass, aircraft, f.Amenities, f.Baggage.CarryOn, f.Baggage.Checked)
}

func TestSearchProviderMergesAndNormalizes(t *testing.T) {
	result, err := newStubs(t).aggregation().SearchProvider(context.Background(), validCriteria())
	if err != nil {
		t.Fatal(err)
	}
	if result.ProvidersQueried != 4 || result.ProvidersSucceeded != 4 || result.ProvidersFailed != 0 {
		t.Errorf("unexpected provider counts: %+v", result)
	}
	var got []string
	for _, f := range result.Flights {
		got = append(got, summarize(f))
	}
	want := []string{
		"GA400_GarudaIndonesia CGK>DPS 2025-12-15T06:00:00+07:00>2025-12-15T08:50:00+08:00 110m stops=0 IDR1250000 seats=28 economy [Boeing 737-800] [wifi meal entertainment] cabin=1 piece hold=2 pieces",
		"GA410_GarudaIndonesia CGK>DPS 2025-12-15T09:30:00+07:00>2025-12-15T12:25:00+08:00 115m stops=0 IDR1450000 seats=15 economy [Airbus A330-300] [wifi power_outlet meal entertainment] cabin=1 piece hold=2 pieces",
		"GA315_GarudaIndonesia CGK>DPS 2025-12-15T14:00:00+07:00>2025-12-15T18:45:00+08:00 225m stops=1 IDR1850000 seats=22 economy [Boeing 737] [] cabin=1 piece hold=2 pieces",
		"JT740_LionAir CGK>DPS 2025-12-15T05:30:00+07:00>2025-12-15T08:15:00+08:00 105m stops=0 IDR950000 seats=45 economy [Boeing 737-900ER] [] cabin=7 kg hold=20 kg",
		"JT742_LionAir CGK>DPS 2025-12-15T11:45:00+07:00>2025-12-15T14:35:00+08:00 110m stops=0 IDR890000 seats=38 economy [Boeing 737-800] [] cabin=7 kg hold=20 kg",
		"JT650_LionAir CGK>DPS 2025-12-15T16:20:00+07:00>2025-12-15T21:10:00+08:00 230m stops=1 IDR780000 seats=52 economy [Boeing 737-800] [] cabin=7 kg hold=20 kg",
		"ID6514_BatikAir CGK>DPS 2025-12-15T07:15:00+07:00>2025-12-15T10:00:00+08:00 105m stops=0 IDR1100000 seats=32 economy [Airbus A320] [snack beverage] cabin=7kg hold=20kg",
		"ID6520_BatikAir CGK>DPS 2025-12-15T13:30:00+07:00>2025-12-15T16:20:00+08:00 110m stops=0 IDR1180000 seats=18 economy [Boeing 737-800] [meal beverage entertainment] cabin=7kg hold=20kg",
		"ID7042_BatikAir CGK>DPS 2025-12-15T18:45:00+07:00>2025-12-15T23:50:00+08:00 245m stops=1 IDR950000 seats=41 economy [Airbus A320] [snack] cabin=7kg hold=20kg",
		"QZ520_AirAsia CGK>DPS 2025-12-15T04:45:00+07:00>2025-12-15T07:25:00+08:00 100m stops=0 IDR650000 seats=67 economy [-] [] cabin=Cabin baggage only hold=Additional fee",
		"QZ524_AirAsia CGK>DPS 2025-12-15T10:00:00+07:00>2025-12-15T12:45:00+08:00 105m stops=0 IDR720000 seats=54 economy [-] [] cabin=Cabin baggage only hold=Additional fee",
		"QZ532_AirAsia CGK>DPS 2025-12-15T19:30:00+07:00>2025-12-15T22:10:00+08:00 100m stops=0 IDR595000 seats=72 economy [-] [] cabin=Cabin baggage only hold=Additional fee",
		"QZ7250_AirAsia CGK>DPS 2025-12-15T15:15:00+07:00>2025-12-15T20:35:00+08:00 260m stops=1 IDR485000 seats=88 economy [-] [] cabin=Cabin baggage only hold=Additional fee",
	}
	if !slices.Equal(got, want) {
		t.Errorf("got:\n%q\nwant:\n%q", got, want)
	}
}

func TestSearchProviderOutputFormat(t *testing.T) {
	result, err := newStubs(t).aggregation().SearchProvider(context.Background(), validCriteria())
	if err != nil {
		t.Fatal(err)
	}
	got, err := json.Marshal(result.Flights[len(result.Flights)-1])
	if err != nil {
		t.Fatal(err)
	}
	want := `{"id":"QZ7250_AirAsia","provider":"AirAsia","airline":{"name":"AirAsia","code":"QZ"},` +
		`"flight_number":"QZ7250",` +
		`"departure":{"airport":"CGK","city":"Jakarta","datetime":"2025-12-15T15:15:00+07:00","timestamp":1765786500},` +
		`"arrival":{"airport":"DPS","city":"Denpasar","datetime":"2025-12-15T20:35:00+08:00","timestamp":1765802100},` +
		`"duration":{"total_minutes":260,"formatted":"4h 20m"},"stops":1,` +
		`"price":{"amount":485000,"currency":"IDR","formatted":"Rp485.000"},"available_seats":88,"cabin_class":"economy",` +
		`"aircraft":null,"amenities":[],` +
		`"baggage":{"carry_on":"Cabin baggage only","checked":"Additional fee"}}`
	if string(got) != want {
		t.Errorf("got  %s\nwant %s", got, want)
	}
}

func TestSearchProviderFiltersByCriteria(t *testing.T) {
	criteria := validCriteria()
	criteria.Passengers = 70
	result, err := newStubs(t).aggregation().SearchProvider(context.Background(), criteria)
	if err != nil || len(result.Flights) != 2 {
		t.Errorf("got (%d flights, %v), want (2, nil)", len(result.Flights), err)
	}
}

func TestSearchProviderSkipsInvalidFlight(t *testing.T) {
	s := newStubs(t)
	s.lion.flights[0].Pricing.Total = 0
	result, err := s.aggregation().SearchProvider(context.Background(), validCriteria())
	if err != nil || len(result.Flights) != 12 || result.ProvidersFailed != 0 {
		t.Errorf("got (%d flights, %d failed, %v), want (12, 0, nil)", len(result.Flights), result.ProvidersFailed, err)
	}
}

func TestSearchProviderToleratesPartialFailure(t *testing.T) {
	s := newStubs(t)
	s.airasia.err = errProvider
	result, err := s.aggregation().SearchProvider(context.Background(), validCriteria())
	if err != nil {
		t.Fatal(err)
	}
	if len(result.Flights) != 9 || result.ProvidersSucceeded != 3 || result.ProvidersFailed != 1 {
		t.Errorf("got %d flights, %d succeeded, %d failed, want 9, 3, 1",
			len(result.Flights), result.ProvidersSucceeded, result.ProvidersFailed)
	}
}

func TestSearchProviderAllFailed(t *testing.T) {
	s := &stubs{}
	s.garuda.err, s.lion.err, s.batik.err, s.airasia.err = errProvider, errProvider, errProvider, errProvider
	_, err := s.aggregation().SearchProvider(context.Background(), validCriteria())
	if !errors.Is(err, ErrAllProvidersFailed) || !errors.Is(err, errProvider) {
		t.Errorf("got %v, want ErrAllProvidersFailed wrapping the cause", err)
	}
}

func TestSearchProviderRunsInParallelWithTimeout(t *testing.T) {
	s := newStubs(t)
	first, second := s.aggregation(), s.aggregation()

	synctest.Test(t, func(t *testing.T) {
		s.garuda.delay, s.lion.delay, s.airasia.delay = 100*time.Millisecond, 200*time.Millisecond, 150*time.Millisecond
		s.batik.delay = 400 * time.Millisecond

		start := time.Now()
		if _, err := first.SearchProvider(context.Background(), validCriteria()); err != nil {
			t.Fatal(err)
		}
		if got := time.Since(start); got != 400*time.Millisecond {
			t.Errorf("took %v, want 400ms (the slowest provider)", got)
		}

		s.batik.delay = time.Hour
		start = time.Now()
		result, err := second.SearchProvider(context.Background(), validCriteria())
		if err != nil || len(result.Flights) != 10 || result.ProvidersFailed != 1 {
			t.Errorf("got (%d flights, %d failed, %v), want (10, 1, nil)", len(result.Flights), result.ProvidersFailed, err)
		}
		if got := time.Since(start); got != providerTimeout {
			t.Errorf("took %v, want %v", got, providerTimeout)
		}
	})
}

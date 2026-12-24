package handler

import (
	"fmt"
	"strings"
	"time"

	modelGeneral "github.com/faisalmazid/bookcabin/internal/model/general"
)

const maxSegments = 5

type searchRequest struct {
	segment
	searchOptions
	ReturnDate *string `json:"returnDate"`
}

type multiCityRequest struct {
	searchOptions
	Segments []segment `json:"segments"`
}

type segment struct {
	Origin        string `json:"origin"`
	Destination   string `json:"destination"`
	DepartureDate string `json:"departureDate"`
}

type searchOptions struct {
	Passengers int           `json:"passengers"`
	CabinClass string        `json:"cabinClass"`
	Filters    searchFilters `json:"filters"`
	SortBy     string        `json:"sortBy"`
}

type searchFilters struct {
	MinPrice           int64     `json:"minPrice"`
	MaxPrice           int64     `json:"maxPrice"`
	MaxStops           *int      `json:"maxStops"`
	MaxDurationMinutes int       `json:"maxDurationMinutes"`
	Airlines           []string  `json:"airlines"`
	DepartureTime      timeRange `json:"departureTime"`
	ArrivalTime        timeRange `json:"arrivalTime"`
}

type timeRange struct {
	From string `json:"from"`
	To   string `json:"to"`
}

func (r searchRequest) criteria() modelGeneral.SearchCriteria {
	criteria := r.searchOptions.criteria(r.segment)
	if r.ReturnDate != nil {
		criteria.ReturnDate = *r.ReturnDate
	}
	return criteria
}

func (r multiCityRequest) trips() []modelGeneral.SearchCriteria {
	trips := make([]modelGeneral.SearchCriteria, len(r.Segments))
	for i, s := range r.Segments {
		trips[i] = r.searchOptions.criteria(s)
	}
	return trips
}

func (o searchOptions) criteria(s segment) modelGeneral.SearchCriteria {
	return modelGeneral.SearchCriteria{
		Origin:        strings.ToUpper(s.Origin),
		Destination:   strings.ToUpper(s.Destination),
		DepartureDate: s.DepartureDate,
		Passengers:    o.Passengers,
		CabinClass:    o.cabinClass(),
	}
}

func (o searchOptions) cabinClass() modelGeneral.CabinClass {
	return modelGeneral.CabinClass(strings.ToLower(o.CabinClass))
}

func (o searchOptions) sortBy() modelGeneral.SortBy {
	return modelGeneral.SortBy(o.SortBy)
}

func (f searchFilters) filter() modelGeneral.Filter {
	return modelGeneral.Filter{
		MinPrice:           f.MinPrice,
		MaxPrice:           f.MaxPrice,
		MaxStops:           f.MaxStops,
		MaxDurationMinutes: f.MaxDurationMinutes,
		Airlines:           f.Airlines,
		DepartureTime:      modelGeneral.TimeRange(f.DepartureTime),
		ArrivalTime:        modelGeneral.TimeRange(f.ArrivalTime),
	}
}

type problems []string

func (p *problems) check(ok bool, format string, args ...any) {
	if !ok {
		*p = append(*p, fmt.Sprintf(format, args...))
	}
}

func (r searchRequest) validate() []string {
	var p problems
	r.segment.validate(&p, "")
	if r.ReturnDate != nil {
		p.check(isDate(*r.ReturnDate), "returnDate must be null or a date such as 2025-12-20")
		p.check(!isDate(*r.ReturnDate) || *r.ReturnDate >= r.DepartureDate, "returnDate must not be before departureDate")
	}
	r.searchOptions.validate(&p)
	return p
}

func (r multiCityRequest) validate() []string {
	var p problems
	p.check(len(r.Segments) >= 2 && len(r.Segments) <= maxSegments, "segments must contain 2 to %d routes", maxSegments)
	if len(r.Segments) <= maxSegments {
		for i, s := range r.Segments {
			s.validate(&p, fmt.Sprintf("segments[%d].", i))
		}
	}
	r.searchOptions.validate(&p)
	return p
}

func (s segment) validate(p *problems, prefix string) {
	p.check(isAirportCode(s.Origin), "%sorigin must be a 3-letter airport code", prefix)
	p.check(isAirportCode(s.Destination), "%sdestination must be a 3-letter airport code", prefix)
	p.check(s.Origin == "" || !strings.EqualFold(s.Origin, s.Destination), "%sorigin and destination must differ", prefix)
	p.check(isDate(s.DepartureDate), "%sdepartureDate must be a date such as 2025-12-15", prefix)
}

func (o searchOptions) validate(p *problems) {
	p.check(o.Passengers >= 1, "passengers must be at least 1")
	p.check(o.cabinClass().IsValid(), "cabinClass must be economy, premium_economy, business or first")

	f := o.Filters
	p.check(f.MinPrice >= 0 && f.MaxPrice >= 0, "filters.minPrice and filters.maxPrice must not be negative")
	p.check(f.MaxPrice == 0 || f.MinPrice <= f.MaxPrice, "filters.minPrice must not be above filters.maxPrice")
	p.check(f.MaxStops == nil || *f.MaxStops >= 0, "filters.maxStops must not be negative")
	p.check(f.MaxDurationMinutes >= 0, "filters.maxDurationMinutes must not be negative")
	p.check(f.DepartureTime.isValid(), "filters.departureTime must use times such as 06:00")
	p.check(f.ArrivalTime.isValid(), "filters.arrivalTime must use times such as 06:00")
}

func isAirportCode(s string) bool {
	return len(s) == 3 && strings.Trim(strings.ToUpper(s), "ABCDEFGHIJKLMNOPQRSTUVWXYZ") == ""
}

func isDate(s string) bool {
	_, err := time.Parse(time.DateOnly, s)
	return err == nil
}

func (r timeRange) isValid() bool {
	return isTimeOrEmpty(r.From) && isTimeOrEmpty(r.To)
}

func isTimeOrEmpty(s string) bool {
	if s == "" {
		return true
	}
	_, err := time.Parse("15:04", s)
	return err == nil && len(s) == len("15:04")
}

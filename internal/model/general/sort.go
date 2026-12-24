package general

type SortBy string

const (
	SortBestValue     SortBy = "best_value"
	SortPriceAsc      SortBy = "price_asc"
	SortPriceDesc     SortBy = "price_desc"
	SortDurationAsc   SortBy = "duration_asc"
	SortDurationDesc  SortBy = "duration_desc"
	SortDepartureTime SortBy = "departure_time"
	SortArrivalTime   SortBy = "arrival_time"
)

package garudaindonesia

type SearchCriteria struct{}

func (SearchCriteria) CacheKey() string {
	return "all"
}

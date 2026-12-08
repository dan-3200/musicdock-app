package suggestions

type Provider interface {
	GetSearchSuggestions(string) ([]string, error)
}

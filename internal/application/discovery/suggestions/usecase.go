package suggestions

func Execute(provider Provider, input Input) ([]string, error) {
	return provider.GetSearchSuggestions(input.Query)
}

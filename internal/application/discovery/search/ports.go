package search

import "context"

type Searcher interface {
	Search(context.Context, string, int) ([]Result, error)
}

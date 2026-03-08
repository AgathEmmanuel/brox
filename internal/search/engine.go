package search

import "context"

// Engine is the interface all search backends implement.
type Engine interface {
	Search(ctx context.Context, query string, page int) ([]Result, error)
	Name() string
}

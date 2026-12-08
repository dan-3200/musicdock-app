package resolve

import "context"

type Resolver interface {
	Resolve(context.Context, string) (Stream, error)
}

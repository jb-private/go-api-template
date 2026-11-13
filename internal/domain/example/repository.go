package example

import "context"

type Repository interface {
	Create(context.Context, Example) (Example, error)
	Get(context.Context, string) (Example, error)
}

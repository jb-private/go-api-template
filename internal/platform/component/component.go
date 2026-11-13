package component

import "context"

type Lifecycle interface {
	Start(context.Context) error
	Stop(context.Context) error
}
type Readiness interface {
	Name() string
	Check(context.Context) error
}

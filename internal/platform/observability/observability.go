package observability

import (
	"context"
	"time"
)

type Metrics interface {
	Count(string, int64, map[string]string)
	Observe(string, time.Duration, map[string]string)
}
type Span interface{ End(error) }
type Tracer interface {
	Start(context.Context, string) (context.Context, Span)
}

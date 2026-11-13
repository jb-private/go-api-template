package auth

import (
	"context"
	"time"
)

type Claims struct {
	Subject string
	Roles   []string
}
type TokenProvider interface {
	Issue(context.Context, Claims, time.Duration) (string, error)
	Verify(context.Context, string) (Claims, error)
}

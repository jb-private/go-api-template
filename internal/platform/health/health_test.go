package health

import (
	"context"
	"errors"
	"github.com/stretchr/testify/assert"
	"testing"
)

type check struct {
	name string
	err  error
}

func (c check) Name() string                { return c.name }
func (c check) Check(context.Context) error { return c.err }
func TestRegistryReportsFailingCheck(t *testing.T) {
	r := NewRegistry(checkerIn{Checks: []Checker{check{"redis", errors.New("down")}}})
	status, failed := r.Ready(context.Background())
	assert.False(t, status)
	assert.Equal(t, []string{"redis"}, failed)
}

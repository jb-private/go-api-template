package example

import (
	"context"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestServiceCreatesAndGetsExample(t *testing.T) {
	svc := NewService(NewMemoryRepository())
	created, err := svc.Create(context.Background(), "  first  ")
	require.NoError(t, err)
	assert.Equal(t, "first", created.Name)
	got, err := svc.Get(context.Background(), created.ID)
	require.NoError(t, err)
	assert.Equal(t, created, got)
}

func TestServiceRejectsBlankName(t *testing.T) {
	_, err := NewService(NewMemoryRepository()).Create(context.Background(), "  ")
	require.Error(t, err)
}

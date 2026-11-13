package app

import (
	"testing"

	"github.com/CravingCollector-Inc/go-api-template/internal/config"
	"github.com/stretchr/testify/require"
	"go.uber.org/fx"
)

func TestOptionsBuildValidFxGraph(t *testing.T) {
	require.NoError(t, fx.ValidateApp(Options(config.Default())...))
}

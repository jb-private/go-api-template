package extensions

import (
	"github.com/CravingCollector-Inc/go-api-template/internal/config"
	"github.com/stretchr/testify/require"
	"testing"
)

func TestValidateRejectsEnabledFeatureWithoutAdapter(t *testing.T) {
	cfg := config.Default()
	cfg.Features.Redis.Enabled = true
	require.ErrorContains(t, Validate(cfg, Adapters{}), "redis")
}
func TestValidateAcceptsDisabledFeatures(t *testing.T) {
	require.NoError(t, Validate(config.Default(), Adapters{}))
}

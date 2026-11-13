package config

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestLoadUsesEnvironmentOverrides(t *testing.T) {
	t.Setenv("HTTP_PORT", "9090")
	cfg, err := Load("")
	require.NoError(t, err)
	assert.Equal(t, 9090, cfg.HTTP.Port)
}

func TestValidateRejectsInvalidPort(t *testing.T) {
	cfg := Default()
	cfg.HTTP.Port = 0
	require.ErrorContains(t, cfg.Validate(), "http.port")
}

func TestValidateRejectsUnsupportedCloudProvider(t *testing.T) {
	cfg := Default()
	cfg.Features.Cloud.Provider = "azure"
	require.ErrorContains(t, cfg.Validate(), "features.cloud.provider")
}

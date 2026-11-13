package database

import (
	"testing"

	"github.com/CravingCollector-Inc/go-api-template/internal/config"
	"github.com/stretchr/testify/require"
)

func TestValidateRequiresAdapterWhenEnabled(t *testing.T) {
	cfg := config.Default()
	cfg.Database.Enabled = true
	require.ErrorContains(t, Validate(cfg, nil), "Ent adapter")
}

func TestValidateAllowsDisabledDatabase(t *testing.T) {
	require.NoError(t, Validate(config.Default(), nil))
}

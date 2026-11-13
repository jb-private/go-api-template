package database

import (
	"github.com/CravingCollector-Inc/go-api-template/internal/config"
	"go.uber.org/fx"
)

type validationParams struct {
	fx.In
	Config  config.Config
	Adapter Adapter `optional:"true"`
}

func validateParams(p validationParams) error { return Validate(p.Config, p.Adapter) }

var Module = fx.Module("database", fx.Invoke(validateParams))

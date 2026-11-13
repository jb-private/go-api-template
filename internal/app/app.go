package app

import (
	"github.com/CravingCollector-Inc/go-api-template/internal/config"
	"github.com/CravingCollector-Inc/go-api-template/internal/domain/example"
	"github.com/CravingCollector-Inc/go-api-template/internal/platform/extensions"
	"github.com/CravingCollector-Inc/go-api-template/internal/platform/health"
	"github.com/CravingCollector-Inc/go-api-template/internal/platform/logger"
	"github.com/CravingCollector-Inc/go-api-template/internal/platform/server"
	"go.uber.org/fx"
)

func New(cfg config.Config, opts ...fx.Option) *fx.App {
	return fx.New(append(Options(cfg), opts...)...)
}

func Options(cfg config.Config) []fx.Option {
	return []fx.Option{fx.Supply(cfg, extensions.Adapters{}), logger.Module, server.Module, health.Module, example.Module, fx.Invoke(extensions.Validate)}
}

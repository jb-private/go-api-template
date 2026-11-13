package logger

import (
	"fmt"

	"github.com/CravingCollector-Inc/go-api-template/internal/config"
	"go.uber.org/fx"
	"go.uber.org/zap"
)

var Module = fx.Module("logger", fx.Provide(New))

func New(cfg config.Config) (*zap.Logger, error) {
	if cfg.App.Environment == "local" {
		return zap.NewDevelopment()
	}
	log, err := zap.NewProduction()
	if err != nil {
		return nil, fmt.Errorf("create logger: %w", err)
	}
	return log, nil
}

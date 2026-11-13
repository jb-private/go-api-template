package server

import (
	"context"
	"fmt"
	"github.com/CravingCollector-Inc/go-api-template/internal/config"
	"github.com/CravingCollector-Inc/go-api-template/internal/exception"
	appmw "github.com/CravingCollector-Inc/go-api-template/internal/middleware"
	"github.com/gofiber/fiber/v3"
	"go.uber.org/fx"
	"go.uber.org/zap"
)

func New(lc fx.Lifecycle, cfg config.Config, log *zap.Logger) *fiber.App {
	app := fiber.New(fiber.Config{ReadTimeout: cfg.HTTP.ReadTimeout, WriteTimeout: cfg.HTTP.WriteTimeout, ErrorHandler: exception.Handler})
	app.Use(appmw.RequestID(), appmw.Recovery(), appmw.AccessLog(log))
	lc.Append(fx.Hook{OnStart: func(context.Context) error {
		go func() {
			if err := app.Listen(fmt.Sprintf("%s:%d", cfg.HTTP.Host, cfg.HTTP.Port)); err != nil {
				log.Error("http server stopped", zap.Error(err))
			}
		}()
		return nil
	}, OnStop: func(ctx context.Context) error { return app.ShutdownWithContext(ctx) }})
	return app
}

var Module = fx.Module("server", fx.Provide(New))

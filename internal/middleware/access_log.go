package middleware

import (
	"github.com/gofiber/fiber/v3"
	"go.uber.org/zap"
	"time"
)

func AccessLog(log *zap.Logger) fiber.Handler {
	return func(c fiber.Ctx) error {
		started := time.Now()
		err := c.Next()
		log.Info("http request", zap.String("method", c.Method()), zap.String("path", c.Path()), zap.Int("status", c.Response().StatusCode()), zap.Duration("latency", time.Since(started)), zap.String("request_id", RequestIDFrom(c)))
		return err
	}
}

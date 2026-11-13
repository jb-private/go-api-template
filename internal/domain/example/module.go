package example

import (
	"github.com/gofiber/fiber/v3"
	"go.uber.org/fx"
)

var Module = fx.Module("example", fx.Provide(func() Repository { return NewMemoryRepository() }, NewService, NewHandler), fx.Invoke(func(h *Handler, app *fiber.App) { h.Register(app.Group("/api/v1")) }))

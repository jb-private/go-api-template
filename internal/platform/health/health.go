package health

import (
	"context"
	"github.com/gofiber/fiber/v3"
	"go.uber.org/fx"
	"sort"
)

type Checker interface {
	Name() string
	Check(context.Context) error
}
type checkerIn struct {
	fx.In
	Checks []Checker `group:"readiness"`
}
type Registry struct{ checks []Checker }

func NewRegistry(in checkerIn) *Registry { return &Registry{checks: in.Checks} }
func (r *Registry) Ready(ctx context.Context) (bool, []string) {
	var failed []string
	for _, c := range r.checks {
		if c.Check(ctx) != nil {
			failed = append(failed, c.Name())
		}
	}
	sort.Strings(failed)
	return len(failed) == 0, failed
}
func register(app *fiber.App, r *Registry) {
	app.Get("/health", func(c fiber.Ctx) error { return c.JSON(fiber.Map{"status": "UP"}) })
	app.Get("/ready", func(c fiber.Ctx) error {
		ok, failed := r.Ready(c.Context())
		if !ok {
			return c.Status(503).JSON(fiber.Map{"status": "DOWN", "failed": failed})
		}
		return c.JSON(fiber.Map{"status": "UP"})
	})
}

var Module = fx.Module("health", fx.Provide(NewRegistry), fx.Invoke(register))

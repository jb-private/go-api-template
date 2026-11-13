package example

import (
	"github.com/CravingCollector-Inc/go-api-template/internal/exception"
	"github.com/gofiber/fiber/v3"
)

type Handler struct{ service *Service }

func NewHandler(service *Service) *Handler { return &Handler{service: service} }
func (h *Handler) Register(router fiber.Router) {
	group := router.Group("/examples")
	group.Post("/", h.create)
	group.Get("/:id", h.get)
}
func (h *Handler) create(c fiber.Ctx) error {
	var in struct {
		Name string `json:"name"`
	}
	if err := c.Bind().Body(&in); err != nil {
		return exception.Invalid("요청 본문이 올바르지 않습니다.")
	}
	out, err := h.service.Create(c.Context(), in.Name)
	if err != nil {
		return err
	}
	return c.Status(fiber.StatusCreated).JSON(out)
}
func (h *Handler) get(c fiber.Ctx) error {
	out, err := h.service.Get(c.Context(), c.Params("id"))
	if err != nil {
		return err
	}
	return c.JSON(out)
}

package example

import (
	"bytes"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/CravingCollector-Inc/go-api-template/internal/exception"
	"github.com/gofiber/fiber/v3"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestHandlerCreateAndGet(t *testing.T) {
	app := fiber.New(fiber.Config{ErrorHandler: exception.Handler})
	h := NewHandler(NewService(NewMemoryRepository()))
	h.Register(app.Group("/api/v1"))
	req := httptest.NewRequest(http.MethodPost, "/api/v1/examples", bytes.NewBufferString(`{"name":"first"}`))
	req.Header.Set("Content-Type", "application/json")
	res, err := app.Test(req)
	require.NoError(t, err)
	assert.Equal(t, http.StatusCreated, res.StatusCode)
}

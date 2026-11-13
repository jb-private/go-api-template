package exception

import (
	"errors"
	"net/http"
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestStatus(t *testing.T) {
	assert.Equal(t, http.StatusNotFound, Status(NotFound("missing")))
	assert.Equal(t, http.StatusInternalServerError, Status(errors.New("secret")))
}

func TestPublicHidesUnknownError(t *testing.T) {
	body := Public(errors.New("secret database error"), "request-1")
	assert.Equal(t, "INTERNAL_ERROR", body.Code)
	assert.NotContains(t, body.Message, "database")
}

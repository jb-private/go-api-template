package exception

import (
	"errors"
	"net/http"

	"github.com/gofiber/fiber/v3"
)

type AppError struct {
	Code, Message string
	StatusCode    int
	Cause         error
}

func (e *AppError) Error() string { return e.Message }
func (e *AppError) Unwrap() error { return e.Cause }

type Response struct {
	Code      string `json:"code"`
	Message   string `json:"message"`
	RequestID string `json:"request_id,omitempty"`
}

func Invalid(message string) error {
	return &AppError{Code: "INVALID_REQUEST", Message: message, StatusCode: http.StatusBadRequest}
}
func NotFound(message string) error {
	return &AppError{Code: "RESOURCE_NOT_FOUND", Message: message, StatusCode: http.StatusNotFound}
}
func Status(err error) int {
	var target *AppError
	if errors.As(err, &target) {
		return target.StatusCode
	}
	return http.StatusInternalServerError
}
func Public(err error, requestID string) Response {
	var target *AppError
	if errors.As(err, &target) {
		return Response{target.Code, target.Message, requestID}
	}
	return Response{"INTERNAL_ERROR", "서버 오류가 발생했습니다.", requestID}
}
func Handler(c fiber.Ctx, err error) error {
	return c.Status(Status(err)).JSON(Public(err, c.GetRespHeader("X-Request-ID")))
}

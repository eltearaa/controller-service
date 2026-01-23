package response

import (
	"encoding/json"
	"errors"
	"net/http"

	"github.com/eltearaa/controller-service/internal/infrastructure/errs"
	"github.com/gofiber/fiber/v2"
)

type BaseResponse struct {
	Message string `json:"message"`
	Data    any    `json:"data,omitempty"`
}

func SetSuccessResponse(c *fiber.Ctx, message string, data any) error {
	return c.Status(fiber.StatusOK).
		JSON(&BaseResponse{
			Message: message,
			Data:    data,
		})
}

func SetErrorResponse(c *fiber.Ctx, err error) error {
	var errorBuilder *errs.ErrorBuilder
	if errors.As(err, &errorBuilder) {
		return c.Status(errorBuilder.StatusCode).
			JSON(&BaseResponse{
				Message: errorBuilder.Error(),
			})
	}

	return c.Status(http.StatusInternalServerError).
		JSON(&BaseResponse{
			Message: err.Error(),
		})
}

func SetMiddlewareResponse(w http.ResponseWriter, code int, message string) {
	w.WriteHeader(code)
	baseResponse := BaseResponse{
		Message: message,
	}

	bytes, err := json.Marshal(baseResponse)
	if err != nil {
		return
	}

	_, err = w.Write(bytes)
	if err != nil {
		return
	}
}

package response

import (
	"encoding/json"
	"errors"
	"net/http"

	infracontext "github.com/eltearaa/controller-service/internal/infrastructure/context"
	"github.com/eltearaa/controller-service/internal/infrastructure/errs"
	"github.com/gofiber/fiber/v2"
)

type BaseResponse struct {
	RequestID string `json:"request_id,omitempty"`
	Message   string `json:"message"`
	Data      any    `json:"data,omitempty"`
}

func SetSuccessResponse(c *fiber.Ctx, code int, message string, data any) error {
	return c.Status(code).
		JSON(&BaseResponse{
			RequestID: infracontext.GetRequestIDFromContext(c.Context()),
			Message:   message,
			Data:      data,
		})
}

func SetErrorResponse(c *fiber.Ctx, err error) error {
	requestID := infracontext.GetRequestIDFromContext(c.Context())

	var errorBuilder *errs.ErrorBuilder
	if errors.As(err, &errorBuilder) {
		return c.Status(errorBuilder.StatusCode).
			JSON(&BaseResponse{
				RequestID: requestID,
				Message:   errorBuilder.ErrorMessage(),
			})
	}

	return c.Status(http.StatusInternalServerError).
		JSON(&BaseResponse{
			RequestID: requestID,
			Message:   err.Error(),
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

package middleware

import (
	"encoding/json"
	"net/http"
	"path"
	"runtime"
	"runtime/debug"
	"strings"

	infracontext "github.com/eltearaa/controller-service/internal/infrastructure/context"
	"github.com/eltearaa/controller-service/internal/infrastructure/log"
	"github.com/eltearaa/controller-service/internal/model/response"
	"github.com/gofiber/fiber/v2"
	"go.uber.org/zap"
)

func RecoverMiddleware() fiber.Handler {
	return func(c *fiber.Ctx) error {
		defer func() {
			rec := recover()
			if rec != nil {
				ctx := c.Context()
				logger := log.Get(ctx)

				err := c.Status(fiber.StatusInternalServerError).JSON(response.Base{
					RequestID: infracontext.GetRequestIDFromContext(ctx),
					Message:   http.StatusText(http.StatusInternalServerError),
				})
				if err != nil {
					logger.Error("error setting response", zap.Error(err))
					return
				}

				stackJSON, err := json.Marshal(parseStack(string(debug.Stack())))
				if err != nil {
					logger.Error("error marshalling stack", zap.Error(err))
					return
				}

				logger.Error("unexpected panic", zap.Error(rec.(runtime.Error)), zap.String("stack", string(stackJSON)))
			}
		}()

		return c.Next()
	}
}

type stackFrame struct {
	Function string `json:"function"`
	File     string `json:"file"`
}

func parseStack(stack string) []stackFrame {
	lines := strings.Split(stack, "\n")
	var stackFrames []stackFrame

	for i := 0; i < len(lines)-1; i++ {
		if strings.HasPrefix(lines[i], "\t") && i > 0 {
			file := strings.Split(lines[i], " ")[0]
			stackFrames = append(stackFrames, stackFrame{
				Function: path.Base(lines[i-1]),
				File:     path.Base(file),
			})
		}
	}

	return stackFrames[3:]
}

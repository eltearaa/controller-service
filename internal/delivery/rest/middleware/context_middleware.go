package middleware

import (
	"context"
	"net/http"

	infracontext "github.com/eltearaa/controller-service/internal/infrastructure/context"
	"github.com/google/uuid"
)

func ContextMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		next.ServeHTTP(w, r.WithContext(context.WithValue(
			r.Context(),
			infracontext.RequestIDContextKey,
			uuid.New().String(),
		)))
	})
}

package middleware

import (
	"net/http"

	"github.com/eltearaa/controller-service/internal/infrastructure/config"
	"github.com/eltearaa/controller-service/internal/model/response"
)

func ServiceKeyMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		header := r.Header.Get("x-service-key")
		if header != config.GetServiceKey() {
			response.SetMiddlewareResponse(w, http.StatusUnauthorized, http.StatusText(http.StatusUnauthorized))
			return
		}

		next.ServeHTTP(w, r)
	})
}

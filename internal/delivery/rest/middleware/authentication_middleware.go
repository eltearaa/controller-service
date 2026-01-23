package middleware

import (
	"net/http"

	"github.com/eltearaa/controller-service/internal/infrastructure/config"
	"github.com/eltearaa/controller-service/internal/model/response"
)

func AuthenticationMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		header := r.Header.Get("x-admin-key")
		if header != config.GetAdminKey() {
			response.SetMiddlewareResponse(w, http.StatusUnauthorized, http.StatusText(http.StatusUnauthorized))
			return
		}

		next.ServeHTTP(w, r)
	})
}

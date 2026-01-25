package middleware

import (
	"net/http"
	"strings"

	"github.com/eltearaa/controller-service/internal/infrastructure/config"
	"github.com/eltearaa/controller-service/internal/model/response"
	"github.com/eltearaa/controller-service/internal/usecase"
)

func AdminAuthenticationMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		adminKey := r.Header.Get("x-admin-key")
		if adminKey != config.GetAPIAdminKey() {
			response.SetMiddlewareResponse(w, http.StatusUnauthorized, http.StatusText(http.StatusUnauthorized))
			return
		}

		next.ServeHTTP(w, r)
	})
}

func AgentAuthenticationMiddleware(agentUseCase usecase.AgentUseCaseInterface) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(authenticateAgent(next, agentUseCase))
	}
}

func authenticateAgent(next http.Handler, agentUseCase usecase.AgentUseCaseInterface) func(w http.ResponseWriter, r *http.Request) {
	return func(w http.ResponseWriter, r *http.Request) {
		ctx := r.Context()
		authHeader := r.Header.Get("Authorization")

		if !strings.HasPrefix(authHeader, "Bearer ") {
			response.SetMiddlewareResponse(w, http.StatusUnauthorized, http.StatusText(http.StatusUnauthorized))
			return
		}

		agentToken := strings.TrimPrefix(authHeader, "Bearer ")
		isAuthenticated, err := agentUseCase.AuthenticateAgentToken(ctx, agentToken)
		if err != nil {
			response.SetMiddlewareResponse(w, http.StatusInternalServerError, http.StatusText(http.StatusInternalServerError))
			return
		}

		if !isAuthenticated {
			response.SetMiddlewareResponse(w, http.StatusUnauthorized, http.StatusText(http.StatusUnauthorized))
			return
		}

		next.ServeHTTP(w, r)
	}
}

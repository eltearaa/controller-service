package rest

import (
	"github.com/eltearaa/controller-service/internal/delivery/rest/handler"
	"github.com/eltearaa/controller-service/internal/delivery/rest/middleware"
	"github.com/gofiber/fiber/v2"
	"github.com/gofiber/fiber/v2/middleware/adaptor"
)

func SetupRoutes(
	app *fiber.App,
	agentHandler *handler.AgentHandler,
	configurationHandler *handler.ConfigurationHandler,
) {
	root := app.Group("/api/v1")
	root.Use(adaptor.HTTPMiddleware(middleware.ContextMiddleware))

	agent := root.Group("/agents")
	agent.Use(adaptor.HTTPMiddleware(middleware.ServiceKeyMiddleware))
	agent.Post("/", agentHandler.RegisterAgent)

	config := root.Group("/config")
	config.Use(adaptor.HTTPMiddleware(middleware.AuthenticationMiddleware))
	config.Post("/", configurationHandler.CreateConfiguration)
}

package rest

import (
	"github.com/eltearaa/controller-service/internal/delivery/rest/handler"
	"github.com/eltearaa/controller-service/internal/delivery/rest/middleware"
	"github.com/eltearaa/controller-service/internal/usecase"
	"github.com/gofiber/fiber/v2"
	"github.com/gofiber/fiber/v2/middleware/adaptor"
	"github.com/gofiber/fiber/v2/middleware/etag"
)

func SetupRoutes(
	app *fiber.App,
	agentHandler *handler.AgentHandler,
	configurationHandler *handler.ConfigurationHandler,

	agentUseCase usecase.AgentUseCaseInterface,
) {
	root := app.Group("/api/v1")
	root.Use(middleware.RecoverMiddleware())
	root.Use(adaptor.HTTPMiddleware(middleware.ContextMiddleware))

	agent := root.Group("/agents")
	agent.Use(adaptor.HTTPMiddleware(middleware.ServiceKeyMiddleware))
	agent.Post("/", agentHandler.RegisterAgent)

	config := root.Group("/config")
	config.Get(
		"/",
		etag.New(etag.Config{}),
		adaptor.HTTPMiddleware(middleware.AgentAuthenticationMiddleware(agentUseCase)),
		configurationHandler.GetConfiguration,
	)
	config.Post(
		"/",
		adaptor.HTTPMiddleware(middleware.AdminAuthenticationMiddleware),
		configurationHandler.CreateConfiguration,
	)

}

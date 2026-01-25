package rest

import (
	_ "github.com/eltearaa/controller-service/docs"
	"github.com/eltearaa/controller-service/internal/delivery/rest/handler"
	"github.com/eltearaa/controller-service/internal/delivery/rest/middleware"
	"github.com/eltearaa/controller-service/internal/usecase"
	"github.com/gofiber/contrib/swagger"
	"github.com/gofiber/fiber/v2"
	"github.com/gofiber/fiber/v2/middleware/adaptor"
	"github.com/gofiber/fiber/v2/middleware/etag"
)

// SetupRoutes @title Controller Service API
//
//	@version		1.0
//	@description	Central configuration management service
//	@contact.name	Lumban Toruan Ebin Elbentor
//	@contact.email	lumbantoruanebin@gmail.com
//	@host			localhost:8080
//	@BasePath		/
func SetupRoutes(
	app *fiber.App,
	agentHandler *handler.AgentHandler,
	configurationHandler *handler.ConfigurationHandler,

	agentUseCase usecase.AgentUseCaseInterface,
) {
	app.Use(swagger.New(swagger.Config{
		BasePath: "/",
		FilePath: "./docs/swagger.json",
		Path:     "swagger",
		Title:    "Swagger API Docs",
	}))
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

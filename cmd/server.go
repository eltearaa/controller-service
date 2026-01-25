package cmd

import (
	"context"
	"fmt"

	"github.com/eltearaa/controller-service/internal/delivery/rest"
	"github.com/eltearaa/controller-service/internal/delivery/rest/handler"
	"github.com/eltearaa/controller-service/internal/infrastructure/config"
	"github.com/eltearaa/controller-service/internal/infrastructure/database"
	"github.com/eltearaa/controller-service/internal/infrastructure/log"
	"github.com/eltearaa/controller-service/internal/repository"
	"github.com/eltearaa/controller-service/internal/usecase"
	"github.com/go-playground/validator/v10"
	"go.uber.org/zap"

	"github.com/gofiber/fiber/v2"
	"github.com/spf13/cobra"
)

var server = &cobra.Command{
	Use:   "server",
	Short: "Run REST server",
	Run:   runHTTPServer,
}

func init() {
	root.AddCommand(server)
}

func runHTTPServer(_ *cobra.Command, _ []string) {
	ctx := context.Background()

	logger := log.Get(ctx)
	defer func() {
		err := logger.Sync()
		if err != nil {
			panic(err)
		}
	}()

	db := database.NewDB(ctx, &database.Configuration{
		Host:                  config.GetDBHost(),
		Port:                  config.GetDBPort(),
		User:                  config.GetDBUser(),
		Password:              config.GetDBPassword(),
		DBName:                config.GetDBName(),
		MaxIdleConnection:     config.GetDBMaxIdleConnection(),
		MaxOpenConnection:     config.GetDBMaxOpenConnection(),
		ConnectionMaxIdleTime: config.GetDBConnectionMaxIdleTime(),
		ConnectionMaxLifeTime: config.GetDBConnectionMaxLifeTime(),
		SSLMode:               config.GetDBSSLMode(),
	})

	structValidator := validator.New()

	agentRepository := repository.NewAgentRepository(db)
	configurationRepository := repository.NewConfigurationRepository(db)

	agentUseCase := usecase.NewAgentUseCase(agentRepository)
	configurationUseCase := usecase.NewConfigurationUseCase(configurationRepository)

	agentHandler := handler.NewAgentHandler(agentUseCase)
	configurationHandler := handler.NewConfigurationHandler(configurationUseCase, structValidator)

	restServer := fiber.New(fiber.Config{
		Prefork:       false,
		CaseSensitive: true,
		AppName:       "Controller Service V1.0",
	})

	rest.SetupRoutes(
		restServer,
		agentHandler,
		configurationHandler,
		agentUseCase,
	)

	err := restServer.Listen(fmt.Sprintf(":%s", config.GetServicePort()))
	if err != nil {
		logger.Fatal("Error when starting HTTP server", zap.Error(err))
	}

	err = restServer.Shutdown()
	if err != nil {
		logger.Fatal("Error when shutting down HTTP server", zap.Error(err))
	}
}

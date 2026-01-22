package cmd

import (
	"context"
	"fmt"

	"github.com/eltearaa/controller-service/internal/infrastructure/config"
	"github.com/eltearaa/controller-service/internal/infrastructure/database"
	"github.com/eltearaa/controller-service/internal/infrastructure/log"
	"go.uber.org/zap"

	"github.com/gofiber/fiber/v2"
	"github.com/spf13/cobra"
)

var http = &cobra.Command{
	Use:   "http",
	Short: "Run REST server",
	Run:   runHTTPServer,
}

func init() {
	root.AddCommand(http)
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

	_ = database.NewDB(ctx, &database.Configuration{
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

	restServer := fiber.New(fiber.Config{
		Prefork:       true,
		CaseSensitive: true,
		StrictRouting: true,
		AppName:       "Controller Service V1.0",
	})

	err := restServer.Listen(fmt.Sprintf(":%s", config.GetServicePort()))
	if err != nil {
		logger.Fatal("Error when starting HTTP server", zap.Error(err))
	}

	err = restServer.Shutdown()
	if err != nil {
		logger.Fatal("Error when shutting down HTTP server", zap.Error(err))
	}
}

package cmd

import (
	"context"

	"github.com/eltearaa/controller-service/internal/infrastructure/log"
	"github.com/spf13/cobra"
	"go.uber.org/zap"
)

var root = &cobra.Command{
	Use:   "controller-service",
	Short: "Central configuration management service",
}

func Execute() {
	ctx := context.Background()
	logger := log.Get(ctx)

	err := root.Execute()
	if err != nil {
		logger.Fatal("Error when executing root command", zap.Error(err))
	}
}

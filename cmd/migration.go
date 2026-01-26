package cmd

import (
	"context"
	"errors"

	"github.com/eltearaa/controller-service/internal/infrastructure/config"
	"github.com/eltearaa/controller-service/internal/infrastructure/database"
	"github.com/eltearaa/controller-service/internal/infrastructure/log"
	"go.uber.org/zap"

	_ "github.com/golang-migrate/migrate/v4/source/file"
	_ "github.com/lib/pq"

	"github.com/golang-migrate/migrate/v4"
	"github.com/golang-migrate/migrate/v4/database/postgres"
	"github.com/spf13/cobra"
)

type migrationDirection string

func newMigrationDirection(str string) (migrationDirection, error) {
	switch str {
	case "up":
		return upMigration, nil
	case "down":
		return downMigration, nil
	default:
		return "", errors.New("invalid migration direction")
	}
}

const (
	upMigration   migrationDirection = "up"
	downMigration migrationDirection = "down"
)

var migration = &cobra.Command{
	Use:   "migration",
	Short: "Run migrations",
	Run:   runMigration,
}

func runMigration(_ *cobra.Command, args []string) {
	ctx := context.Background()
	logger := log.Get(ctx)

	direction, err := newMigrationDirection(args[0])
	if err != nil {
		logger.Fatal("invalid migration direction", zap.Error(err))
	}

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

	conn, err := db.DB()
	if err != nil {
		logger.Fatal("failed to connect to database", zap.Error(err))
	}

	driver, err := postgres.WithInstance(conn, &postgres.Config{})
	if err != nil {
		logger.Fatal("failed to create database driver", zap.Error(err))
	}

	dbMigration, err := migrate.NewWithDatabaseInstance(
		"file://internal/infrastructure/database/migration",
		"postgres",
		driver,
	)
	if err != nil {
		logger.Fatal("failed to create migration instance", zap.Error(err))
	}

	switch direction {
	case upMigration:
		err = dbMigration.Up()
	case downMigration:
		err = dbMigration.Down()
	}
	switch {
	case errors.Is(err, migrate.ErrNoChange):
		logger.Info("no migration change")
	case err != nil:
		logger.Fatal("error running migration", zap.Error(err))
	}

	logger.Info("migrated successfully")
}

func init() {
	migration.Flags().Int("step", 0, "migration step")
	root.AddCommand(migration)
}

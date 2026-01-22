package database

import (
	"context"
	"fmt"
	"time"

	"github.com/eltearaa/controller-service/internal/infrastructure/log"
	"go.uber.org/zap"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"
)

type Configuration struct {
	Host                  string
	Port                  string
	User                  string
	Password              string
	DBName                string
	MaxIdleConnection     int
	MaxOpenConnection     int
	ConnectionMaxIdleTime time.Duration
	ConnectionMaxLifeTime time.Duration
	SSLMode               string
}

func NewDB(ctx context.Context, configuration *Configuration) *gorm.DB {
	logger := log.Get(ctx)

	db, err := gorm.Open(postgres.Open(fmt.Sprintf(
		"host=%s port=%s user=%s password=%s dbname=%s timezone=UTC sslmode=%s",
		configuration.Host,
		configuration.Port,
		configuration.User,
		configuration.Password,
		configuration.DBName,
		configuration.SSLMode,
	)), &gorm.Config{
		NowFunc: time.Now().UTC,
	})
	if err != nil {
		logger.Fatal("failed to connect database", zap.Error(err))
	}

	conn, err := db.DB()
	if err != nil {
		logger.Fatal("failed to connect database", zap.Error(err))
	}

	conn.SetMaxIdleConns(configuration.MaxIdleConnection)
	conn.SetConnMaxIdleTime(configuration.ConnectionMaxIdleTime)
	conn.SetMaxOpenConns(configuration.MaxOpenConnection)
	conn.SetConnMaxLifetime(configuration.ConnectionMaxLifeTime)

	return db
}

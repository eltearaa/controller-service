package repository

import (
	"context"

	"github.com/eltearaa/controller-service/internal/domain"
	"github.com/eltearaa/controller-service/internal/infrastructure/errs"
	"github.com/eltearaa/controller-service/internal/infrastructure/log"
	"go.uber.org/zap"
	"gorm.io/gorm"
)

func NewConfigurationRepository(
	db *gorm.DB,
) *ConfigurationRepository {
	return &ConfigurationRepository{
		db: db,
	}
}

var _ domain.ConfigurationRepositoryInterface = (*ConfigurationRepository)(nil)

type ConfigurationRepository struct {
	db *gorm.DB
}

func (cr *ConfigurationRepository) GetLatestByID(ctx context.Context) (configuration *domain.Configuration, err error) {
	logger := log.Get(ctx)

	err = cr.db.WithContext(ctx).
		Last(&configuration).
		Error
	if err != nil {
		logger.Error("error getting latest configuration", zap.Error(err))
		err = errs.NewDatabaseError(err)
	}

	return
}

func (cr *ConfigurationRepository) Save(ctx context.Context, configuration *domain.Configuration) (err error) {
	logger := log.Get(ctx).With(zap.Any("configuration", configuration))

	err = cr.db.WithContext(ctx).
		Save(configuration).
		Error
	if err != nil {
		logger.Error("error saving configuration", zap.Error(err))
		err = errs.NewDatabaseError(err)
	}

	return
}

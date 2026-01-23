package usecase

import (
	"context"

	"github.com/eltearaa/controller-service/internal/domain"
	"github.com/eltearaa/controller-service/internal/infrastructure/log"
	"go.uber.org/zap"
	"gorm.io/datatypes"
)

type ConfigurationInterface interface {
	CreateConfiguration(ctx context.Context, configuration *domain.Configuration) (err error)
	GetLatestConfiguration(ctx context.Context) (configuration datatypes.JSON, err error)
}

func NewConfigurationUseCase(
	configurationRepository domain.ConfigurationRepositoryInterface,
) *ConfigurationUseCase {
	return &ConfigurationUseCase{
		configurationRepository: configurationRepository,
	}
}

var _ ConfigurationInterface = (*ConfigurationUseCase)(nil)

type ConfigurationUseCase struct {
	configurationRepository domain.ConfigurationRepositoryInterface
}

func (cuc *ConfigurationUseCase) GetLatestConfiguration(ctx context.Context) (configuration datatypes.JSON, err error) {
	logger := log.Get(ctx)

	latestConfiguration, err := cuc.configurationRepository.GetLatestByID(ctx)
	if err != nil {
		logger.Error("error getting latest configuration", zap.Error(err))
	}

	configuration = latestConfiguration.Data
	return
}

func (cuc *ConfigurationUseCase) CreateConfiguration(ctx context.Context, configuration *domain.Configuration) (err error) {
	logger := log.Get(ctx)

	err = cuc.configurationRepository.Save(ctx, configuration)
	if err != nil {
		logger.Error("error creating configuration", zap.Error(err))
	}

	return
}

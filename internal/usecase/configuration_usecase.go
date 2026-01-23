package usecase

import (
	"context"

	"github.com/eltearaa/controller-service/internal/domain"
	"github.com/eltearaa/controller-service/internal/infrastructure/log"
	"go.uber.org/zap"
)

type ConfigurationInterface interface {
	CreateConfiguration(ctx context.Context, configuration *domain.Configuration) (err error)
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

func (cuc *ConfigurationUseCase) CreateConfiguration(ctx context.Context, configuration *domain.Configuration) (err error) {
	logger := log.Get(ctx)

	err = cuc.configurationRepository.Save(ctx, configuration)
	if err != nil {
		logger.Error("error creating configuration", zap.Error(err))
	}

	return
}

package handler

import (
	"net/http"

	"github.com/eltearaa/controller-service/internal/domain"
	"github.com/eltearaa/controller-service/internal/infrastructure/log"
	"github.com/eltearaa/controller-service/internal/model/request"
	"github.com/eltearaa/controller-service/internal/model/response"
	"github.com/eltearaa/controller-service/internal/usecase"
	"github.com/go-playground/validator/v10"
	"github.com/gofiber/fiber/v2"
	"go.uber.org/zap"
)

type ConfigurationHandler struct {
	configurationUseCase usecase.ConfigurationInterface

	validator *validator.Validate
}

func NewConfigurationHandler(
	configurationUseCase usecase.ConfigurationInterface,
	validator *validator.Validate,
) *ConfigurationHandler {
	return &ConfigurationHandler{
		configurationUseCase: configurationUseCase,
		validator:            validator,
	}
}

func (ch *ConfigurationHandler) CreateConfiguration(c *fiber.Ctx) error {
	ctx := c.Context()
	logger := log.Get(ctx)

	createConfigurationRequest := new(request.CreateConfiguration)
	err := c.BodyParser(createConfigurationRequest)
	if err != nil {
		logger.Error("error parsing body", zap.Error(err))
		return response.SetErrorResponse(c, err)
	}

	err = ch.validator.Struct(createConfigurationRequest)
	if err != nil {
		logger.Error("error validating body", zap.Error(err))
		return response.SetErrorResponse(c, err)
	}

	json, err := createConfigurationRequest.ToJSON()
	if err != nil {
		logger.Error("error converting body to json", zap.Error(err))
		return response.SetErrorResponse(c, err)
	}

	configuration := &domain.Configuration{
		Data: json,
	}
	err = ch.configurationUseCase.CreateConfiguration(ctx, configuration)
	if err != nil {
		logger.Error("error creating configuration", zap.Error(err))
		return response.SetErrorResponse(c, err)
	}

	return response.SetSuccessResponse(c, http.StatusCreated, "success creating configuration", nil)
}

func (ch *ConfigurationHandler) GetConfiguration(c *fiber.Ctx) error {
	ctx := c.Context()
	logger := log.Get(ctx)

	latestConfiguration, err := ch.configurationUseCase.GetLatestConfiguration(ctx)
	if err != nil {
		logger.Error("error getting latest configuration", zap.Error(err))
		return response.SetErrorResponse(c, err)
	}

	return response.SetSuccessResponse(c, http.StatusOK, "success getting latest configuration", latestConfiguration)
}

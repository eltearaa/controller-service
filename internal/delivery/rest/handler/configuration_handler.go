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

// CreateConfiguration godoc
//
//	@Summary		Create a new configuration
//	@Description	Create a new configuration in the system
//	@Tags			config
//	@Accept			json
//	@Produce		json
//
//	@Param			x-admin-key	header		string						true	"Admin Key for authentication"
//	@Param			body		body		request.CreateConfiguration	true	"Configuration data"
//
//	@Success		201			{object}	response.Base				"success creating configuration"
//	@Failure		400			{object}	response.Base				"Bad Request"
//	@Failure		401			{object}	response.Base				"Unauthorized"
//	@Failure		500			{object}	response.Base				"Internal Server Error"
//	@Router			/config [post]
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

// GetConfiguration godoc
//
//	@Summary		Get latest configuration
//	@Description	Retrieve the latest configuration from the system
//	@Tags			config
//	@Produce		json
//
//	@Param			Authorization	header		string			true	"Bearer Key for authentication"
//
//	@Success		200				{object}	response.Base	"success getting latest configuration"
//	@Failure		401				{object}	response.Base	"Unauthorized"
//	@Failure		404				{object}	response.Base	"Not Found"
//	@Failure		500				{object}	response.Base	"Internal Server Error"
//	@Router			/config [get]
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

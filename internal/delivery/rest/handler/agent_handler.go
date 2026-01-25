package handler

import (
	"net/http"

	"github.com/eltearaa/controller-service/internal/infrastructure/log"
	"github.com/eltearaa/controller-service/internal/model/response"
	"github.com/eltearaa/controller-service/internal/usecase"
	"github.com/go-playground/validator/v10"
	"github.com/gofiber/fiber/v2"
	"go.uber.org/zap"
)

type AgentHandler struct {
	agentUseCase usecase.AgentUseCaseInterface

	validator *validator.Validate
}

func NewAgentHandler(agentUseCase usecase.AgentUseCaseInterface) *AgentHandler {
	return &AgentHandler{
		agentUseCase: agentUseCase,
	}
}

// RegisterAgent godoc
//
//	@Summary		Register a new agent
//	@Description	Register a new agent in the system
//	@Tags			agents
//	@Produce		json
//
//	@Param			x-service-key	header		string			true	"Service Key for authentication"
//
//	@Success		201				{object}	response.Base	"success registering new agent"
//	@Failure		401				{object}	response.Base	"Unauthorized"
//	@Failure		400				{object}	response.Base	"Bad Request"
//	@Failure		500				{object}	response.Base	"Internal Server Error"
//	@Router			/agents [post]
func (ah *AgentHandler) RegisterAgent(c *fiber.Ctx) error {
	ctx := c.Context()
	logger := log.Get(ctx)

	agentInformation, err := ah.agentUseCase.RegisterAgent(ctx)
	if err != nil {
		logger.Error("error registering agent", zap.Error(err))
		return response.SetErrorResponse(c, err)
	}

	return response.SetSuccessResponse(c, http.StatusCreated, "success registering new agent", agentInformation)
}

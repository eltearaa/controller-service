package usecase

import (
	"context"

	"github.com/eltearaa/controller-service/internal/domain"
	"github.com/eltearaa/controller-service/internal/infrastructure/log"
	"github.com/eltearaa/controller-service/internal/model/response"
	"go.uber.org/zap"
)

type AgentUseCaseInterface interface {
	RegisterAgent(ctx context.Context) (registerAgentResponse *response.RegisterAgent, err error)
	AuthenticateAgentToken(ctx context.Context, agentToken string) (isAuthenticated bool, err error)
}

func NewAgentUseCase(
	agentRepository domain.AgentRepositoryInterface,
) *AgentUseCase {
	return &AgentUseCase{
		agentRepository: agentRepository,
	}
}

var _ AgentUseCaseInterface = (*AgentUseCase)(nil)

type AgentUseCase struct {
	agentRepository domain.AgentRepositoryInterface
}

func (auc *AgentUseCase) AuthenticateAgentToken(ctx context.Context, agentToken string) (isAuthenticated bool, err error) {
	logger := log.Get(ctx).With(zap.String("agentToken", agentToken))

	exists, err := auc.agentRepository.ExistsByID(ctx, agentToken)
	if err != nil {
		logger.Error("agent token not authenticated", zap.Error(err))
		return
	}

	isAuthenticated = exists
	return
}

func (auc *AgentUseCase) RegisterAgent(ctx context.Context) (registerAgentResponse *response.RegisterAgent, err error) {
	logger := log.Get(ctx)

	agent := &domain.Agent{
		PollIntervalSeconds: 30,
	}
	err = auc.agentRepository.Save(ctx, agent)
	if err != nil {
		logger.Error("error registering agent", zap.Error(err))
		return nil, err
	}

	registerAgentResponse = &response.RegisterAgent{
		AgentID:             agent.ID.String(),
		PollURL:             "/config",
		PollIntervalSeconds: agent.PollIntervalSeconds,
	}
	return
}

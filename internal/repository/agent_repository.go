package repository

import (
	"context"

	"github.com/eltearaa/controller-service/internal/domain"
	"github.com/eltearaa/controller-service/internal/infrastructure/errs"
	"github.com/eltearaa/controller-service/internal/infrastructure/log"
	"go.uber.org/zap"
	"gorm.io/gorm"
)

func NewAgentRepository(
	db *gorm.DB,
) *AgentRepository {
	return &AgentRepository{
		db: db,
	}
}

type AgentRepository struct {
	db *gorm.DB
}

func (ar *AgentRepository) Save(ctx context.Context, agent *domain.Agent) (err error) {
	logger := log.Get(ctx)

	err = ar.db.WithContext(ctx).
		Save(agent).
		Error
	if err != nil {
		logger.Error("failed to save agent", zap.Error(err))
		err = errs.NewDatabaseError(err)
	}

	return
}

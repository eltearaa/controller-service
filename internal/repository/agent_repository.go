package repository

import (
	"context"
	"errors"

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

var _ domain.AgentRepositoryInterface = (*AgentRepository)(nil)

type AgentRepository struct {
	db *gorm.DB
}

func (ar *AgentRepository) ExistsByID(ctx context.Context, id string) (exists bool, err error) {
	logger := log.Get(ctx).With(zap.String("id", id))

	err = ar.db.WithContext(ctx).
		Model(&domain.Agent{}).
		Select("1").
		Where("id = ?", id).
		First(&exists).
		Error

	if errors.Is(err, gorm.ErrRecordNotFound) {
		err = nil
		return
	}

	if err != nil {
		logger.Error("error getting by id", zap.Error(err))
		err = errs.NewDatabaseError(err)
	}

	return
}

func (ar *AgentRepository) Save(ctx context.Context, agent *domain.Agent) (err error) {
	logger := log.Get(ctx)

	err = ar.db.WithContext(ctx).
		Save(agent).
		Error
	if err != nil {
		logger.Error("error saving agent", zap.Error(err))
		err = errs.NewDatabaseError(err)
	}

	return
}

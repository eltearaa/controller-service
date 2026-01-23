package domain

import (
	"context"
	"time"

	"github.com/google/uuid"
)

type AgentRepositoryInterface interface {
	Save(ctx context.Context, agent *Agent) (err error)
	ExistsByID(ctx context.Context, id string) (exists bool, err error)
}

type Agent struct {
	ID                  uuid.UUID `gorm:"type:uuid;primaryKey;default:gen_random_uuid();column:id"`
	PollIntervalSeconds int64     `gorm:"column:poll_interval_seconds"`
	CreatedAt           time.Time `gorm:"column:created_at"`
}

func (Agent) TableName() string {
	return "agent"
}

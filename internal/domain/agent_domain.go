package domain

import (
	"context"

	"github.com/google/uuid"
)

type AgentRepositoryInterface interface {
	Save(ctx context.Context, agent *Agent) (err error)
}

type Agent struct {
	ID                  uuid.UUID `gorm:"type:uuid;primaryKey;default:gen_random_uuid();column:id"`
	PollIntervalSeconds int64     `gorm:"type:int;column:poll_interval_seconds"`
}

func (Agent) TableName() string {
	return "agent"
}

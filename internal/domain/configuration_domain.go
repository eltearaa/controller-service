package domain

import (
	"context"
	"time"

	"gorm.io/datatypes"
)

type ConfigurationRepositoryInterface interface {
	Save(ctx context.Context, configuration *Configuration) error
	GetLatestByID(ctx context.Context) (configuration *Configuration, err error)
}

type Configuration struct {
	ID        int64          `gorm:"type:bigserial;primary_key;column:id"`
	Data      datatypes.JSON `gorm:"column:data"`
	CreatedAt time.Time      `gorm:"column:created_at"`
}

func (Configuration) TableName() string {
	return "configuration"
}

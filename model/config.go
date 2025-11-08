package model

import (
	"context"
	"time"

	"github.com/go-playground/errors/v5"
	"gorm.io/gorm"
)

type Config struct {
	ID        uint      `json:"-" gorm:"primarykey"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
	VersionID uint      `json:"-"`
	Name      string    `json:"name"`
	Value     string    `json:"value"`
	Comment   string    `json:"comment"`
}

func GetConfigs(ctx context.Context, versionID uint) ([]Config, error) {
	configs, err := gorm.G[Config](db).Where("version_id = ?", versionID).Find(ctx)
	if err != nil {
		return nil, errors.Wrap(err, "failed to get configs")
	}
	return configs, nil
}

func GetConfig(ctx context.Context, versionID uint, name string) (*Config, error) {
	config, err := gorm.G[Config](db).Where("version_id = ? AND name = ?", versionID, name).First(ctx)
	if err == gorm.ErrRecordNotFound {
		return nil, nil
	}
	if err != nil {
		return nil, errors.Wrap(err, "failed to get config")
	}
	return &config, err
}

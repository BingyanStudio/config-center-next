package model

import (
	"context"

	"github.com/go-playground/errors/v5"
	"gorm.io/gorm"
)

type Config struct {
	gorm.Model
	VersionID uint

	Name    string
	Value   string
	Comment string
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

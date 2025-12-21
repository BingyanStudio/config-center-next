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
	Type      string    `json:"type"`
	SchemaID  *uint     `json:"-"`
	Value     *string   `json:"value"`
	Comment   *string   `json:"comment"`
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
	if err != nil {
		return nil, errors.Wrap(err, "failed to get config")
	}
	return &config, err
}

func CreateConfig(ctx context.Context, config *Config) error {
	err := gorm.G[Config](db).Create(ctx, config)
	if err != nil {
		return errors.Wrap(err, "failed to create config")
	}

	return nil
}

func UpdateConfig(ctx context.Context, versionID uint, name string, config *Config) error {
	_, err := gorm.G[Config](db).Where("version_id = ? AND name = ?", versionID, name).Updates(ctx, *config)
	if err != nil {
		return errors.Wrap(err, "failed to update config")
	}

	return nil
}

func DeleteConfig(ctx context.Context, versionID uint, name string) error {
	_, err := gorm.G[Config](db).Where("version_id = ? AND name = ?", versionID, name).Delete(ctx)
	if err != nil {
		return errors.Wrap(err, "failed to delete config")
	}

	return nil
}

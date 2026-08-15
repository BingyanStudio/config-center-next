package model

import (
	"context"
	"time"

	"github.com/go-playground/errors/v5"
	"gorm.io/gorm"
)

type Config struct {
	ID        uint `gorm:"primarykey"`
	CreatedAt time.Time
	UpdatedAt time.Time
	VersionID uint   `gorm:"not null;index;index:idx_configs_version_id_name,unique"`
	Name      string `gorm:"type:varchar(63);not null;index:idx_configs_version_id_name,unique"`
	Type      string `gorm:"type:varchar(16);not null"`
	SchemaID  *uint  `gorm:"index"`
	Value     string `gorm:"not null"`
	Comment   string `gorm:"not null"`
}

func GetConfigs(ctx context.Context, versionID uint, fliter QueryFilter) ([]Config, error) {
	configs, err := BuildQuery[Config](db, fliter).Where("version_id = ?", versionID).Find(ctx)
	if err != nil {
		return nil, errors.Wrap(err, "failed to get configs")
	}
	return configs, nil
}

func GetConfigNames(ctx context.Context, versionID uint) ([]string, error) {
	var names []string
	err := db.WithContext(ctx).Model(&Config{}).Where("version_id = ?", versionID).Pluck("name", &names).Error
	if err != nil {
		return nil, errors.Wrap(err, "failed to get config names")
	}
	return names, nil
}

func GetVersionConfigByName(ctx context.Context, versionID uint, name string) (*Config, error) {
	config, err := gorm.G[Config](db).Where("version_id = ? AND name = ?", versionID, name).First(ctx)
	if err != nil {
		return nil, errors.Wrap(err, "failed to get config")
	}
	return &config, nil
}

func GetVersionConfigByID(ctx context.Context, versionID uint, configID uint) (*Config, error) {
	config, err := gorm.G[Config](db).Where("version_id = ? AND id = ?", versionID, configID).First(ctx)
	if err != nil {
		return nil, errors.Wrap(err, "failed to get config")
	}
	return &config, nil
}

func CreateConfig(ctx context.Context, config *Config) error {
	err := gorm.G[Config](db).Create(ctx, config)
	if err != nil {
		return errors.Wrap(err, "failed to create config")
	}

	return nil
}

func UpdateConfig(ctx context.Context, versionID uint, configID uint, d map[string]any) error {
	err := db.WithContext(ctx).Model(&Config{}).Where("version_id = ? AND id = ?", versionID, configID).Updates(d).Error
	if err != nil {
		return errors.Wrap(err, "failed to update config")
	}

	return nil
}

func DeleteConfig(ctx context.Context, versionID uint, configID uint) error {
	_, err := gorm.G[Config](db).Where("version_id = ? AND id = ?", versionID, configID).Delete(ctx)
	if err != nil {
		return errors.Wrap(err, "failed to delete config")
	}

	return nil
}

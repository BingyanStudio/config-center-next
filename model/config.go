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
	VersionID uint
	Name      string
	Type      string
	SchemaID  *uint
	Value     *string `gorm:"not null;default:''"`
	Comment   *string `gorm:"not null;default:''"`
}

func GetConfigs(ctx context.Context, versionID uint, fliter QueryFilter) ([]Config, error) {
	configs, err := BuildQuery[Config](db, fliter).Where("version_id = ?", versionID).Find(ctx)
	if err != nil {
		return nil, errors.Wrap(err, "failed to get configs")
	}
	return configs, nil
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

func UpdateConfig(ctx context.Context, versionID uint, configID uint, clearSchema bool, d *Config) error {
	if err := db.Transaction(func(tx *gorm.DB) error {
		_, err := gorm.G[Config](tx).Where("version_id = ? AND id = ?", versionID, configID).Updates(ctx, *d)
		if err != nil {
			return errors.Wrap(err, "failed to update config columns")
		}

		if clearSchema {
			_, err := gorm.G[Config](tx).Where("version_id = ? AND id = ?", versionID, configID).Select("schema_id").Updates(ctx, Config{})
			if err != nil {
				return errors.Wrap(err, "failed to clear schema id")
			}
		}

		return nil
	}); err != nil {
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

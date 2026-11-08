package model

import (
	"context"
	"time"

	"github.com/go-playground/errors/v5"
	"github.com/sirupsen/logrus"
	"gorm.io/gorm"
)

type Version struct {
	ID            uint      `json:"id" gorm:"primarykey"`
	CreatedAt     time.Time `json:"created_at"`
	UpdatedAt     time.Time `json:"updated_at"`
	ApplicationID uint      `json:"-" gorm:"not null;index;index:idx_versions_application_id_name,unique"`
	Name          string    `json:"name" gorm:"not null;type:varchar(63);index:idx_versions_application_id_name,unique"`
	Comment       string    `json:"comment" gorm:"not null"`

	// for association only, never read or written
	Configs []Config `json:"-" gorm:"constraint:OnDelete:CASCADE;"`
}

func GetVersions(ctx context.Context, appID uint, fliter QueryFilter) ([]Version, error) {
	versions, err := BuildQuery[Version](db, fliter).Where("application_id = ?", appID).Find(ctx)
	if err != nil {
		return nil, errors.Wrap(err, "failed to get versions")
	}

	return versions, nil
}

func GetApplicationVersionByName(ctx context.Context, appID uint, name string) (*Version, error) {
	version, err := gorm.G[Version](db).Where("application_id = ? AND name = ?", appID, name).First(ctx)
	if err != nil {
		return nil, errors.Wrap(err, "failed to get version by name")
	}

	return &version, nil
}

func GetApplicationVersionByID(ctx context.Context, appID uint, versionID uint) (*Version, error) {
	version, err := gorm.G[Version](db).Where("application_id = ? AND id = ?", appID, versionID).First(ctx)
	if err != nil {
		return nil, errors.Wrap(err, "failed to get version by name")
	}

	return &version, nil
}

func GetVersionByID(ctx context.Context, id uint) (*Version, error) {
	version, err := gorm.G[Version](db).Where("id = ?", id).First(ctx)
	if err != nil {
		return nil, errors.Wrap(err, "failed to get version by id")
	}

	return &version, nil
}

func CreateVersion(ctx context.Context, version *Version) error {
	err := gorm.G[Version](db).Create(ctx, version)
	if err != nil {
		return errors.Wrap(err, "failed to create version")
	}

	return nil
}

func CreateVersionFromOld(ctx context.Context, version *Version, oldVersion *Version) error {
	if err := db.Transaction(func(tx *gorm.DB) error {
		err := gorm.G[Version](tx).Create(ctx, version)
		if err != nil {
			return errors.Wrap(err, "failed to create version record")
		}

		configs, err := gorm.G[Config](tx).Where("version_id = ?", oldVersion.ID).Find(ctx)
		if err != nil {
			return errors.Wrap(err, "failed to get old version config records")
		}

		for i := range configs {
			configs[i] = Config{
				VersionID: version.ID,
				Name:      configs[i].Name,
				Type:      configs[i].Type,
				SchemaID:  configs[i].SchemaID,
				Value:     configs[i].Value,
				Comment:   configs[i].Comment,
			}
		}

		err = gorm.G[Config](tx).CreateInBatches(ctx, &configs, 16)
		if err != nil {
			return errors.Wrap(err, "failed to create config records")
		}

		return nil
	}); err != nil {
		return errors.Wrap(err, "failed to create version from old")
	}

	return nil
}

func UpdateVersion(ctx context.Context, appID uint, versionID uint, d map[string]any) error {
	err := db.WithContext(ctx).Model(&Version{}).Where("application_id = ? AND id = ?", appID, versionID).Updates(d).Error
	if err != nil {
		return errors.Wrap(err, "failed to update version")
	}

	return nil
}

func DeleteVersion(ctx context.Context, appID uint, versionID uint) error {
	if err := db.Transaction(func(tx *gorm.DB) error {
		version, err := gorm.G[Version](tx).Where("application_id = ? AND id = ?", appID, versionID).First(ctx)
		if err != nil {
			return errors.Wrap(err, "failed to get version record")
		}

		app, err := gorm.G[Application](tx).Where("id = ?", appID).First(ctx)
		if err != nil {
			return errors.Wrap(err, "failed to get application record")
		}

		if app.CurrentVersionID != nil && *app.CurrentVersionID == version.ID {
			_, err := gorm.G[Application](tx).Where("id = ?", app.ID).Update(ctx, "current_version_id", nil)
			if err != nil {
				return errors.Wrap(err, "failed to update application record")
			}
		}

		_, err = gorm.G[Version](tx).Where("id = ?", version.ID).Delete(ctx)
		if err != nil {
			return errors.Wrap(err, "failed to delete version record")
		}

		return nil
	}); err != nil {
		return errors.Wrap(err, "failed to delete version")
	}

	return nil
}

func TouchVersionUpdatedAt(ctx context.Context, versionID uint) {
	if err := db.WithContext(ctx).Model(&Version{}).
		Where("id = ?", versionID).
		UpdateColumn("updated_at", time.Now()).Error; err != nil {
		logrus.Errorf("touch version updated_at failed: %v", err)
	}
}

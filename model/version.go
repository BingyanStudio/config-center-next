package model

import (
	"context"
	"time"

	"github.com/go-playground/errors/v5"
	"gorm.io/gorm"
)

type Version struct {
	ID            uint      `json:"-" gorm:"primarykey"`
	CreatedAt     time.Time `json:"created_at"`
	UpdatedAt     time.Time `json:"updated_at"`
	ApplicationID uint      `json:"-"`
	Name          string    `json:"name"`
	Comment       *string   `json:"comment"`
	Configs       []Config  `json:"-" gorm:"constraint:OnDelete:CASCADE;"` // for association only, never read or written
}

func GetVersions(ctx context.Context, applicationID uint) ([]Version, error) {
	versions, err := gorm.G[Version](db).Where("application_id = ?", applicationID).Find(ctx)
	if err != nil {
		return nil, errors.Wrap(err, "failed to get versions")
	}

	return versions, nil
}

func GetVersion(ctx context.Context, applicationID uint, name string) (*Version, error) {
	version, err := gorm.G[Version](db).Where("application_id = ? AND name = ?", applicationID, name).First(ctx)
	if err != nil {
		return nil, errors.Wrap(err, "failed to get version")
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

func UpdateVersion(ctx context.Context, applicationID uint, name string, version *Version) error {
	_, err := gorm.G[Version](db).Where("application_id = ? AND name = ?", applicationID, name).Updates(ctx, *version)
	if err != nil {
		return errors.Wrap(err, "failed to update version")
	}

	return nil
}

func DeleteVersion(ctx context.Context, applicationID uint, name string) error {
	_, err := gorm.G[Version](db).Where("application_id = ? AND name = ?", applicationID, name).Delete(ctx)
	if err != nil {
		return errors.Wrap(err, "failed to delete version")
	}

	return nil
}

package model

import (
	"context"
	"time"

	"github.com/go-playground/errors/v5"
	"gorm.io/gorm"
)

type Application struct {
	ID               uint `gorm:"primarykey"`
	CreatedAt        time.Time
	UpdatedAt        time.Time
	Name             string `gorm:"unique"`
	CurrentVersionID *uint
	AllowExternal    *bool
	K8sNamespace     *string
	K8sDeployment    *string
	Comment          *string

	// for association only, never read or written
	Versions []Version `gorm:"constraint:OnDelete:CASCADE;"`
	Schemas  []Schema  `gorm:"constraint:OnDelete:CASCADE;"`
}

func GetApplications(ctx context.Context) ([]Application, error) {
	apps, err := gorm.G[Application](db).Find(ctx)
	if err != nil {
		return nil, errors.Wrap(err, "failed to get application")
	}
	return apps, err
}

func GetApplication(ctx context.Context, name string) (*Application, error) {
	app, err := gorm.G[Application](db).Where("name = ?", name).First(ctx)
	if err != nil {
		return nil, errors.Wrap(err, "failed to get application")
	}
	return &app, err
}

func CreateApplicationWithDefaultVersion(ctx context.Context, app *Application, defaultVersionName string) error {
	if err := db.Transaction(func(tx *gorm.DB) error {
		if err := gorm.G[Application](tx).Create(ctx, app); err != nil {
			return errors.Wrap(err, "failed to create application record")
		}

		version := &Version{
			ApplicationID: app.ID,
			Name:          defaultVersionName,
		}
		if err := gorm.G[Version](tx).Create(ctx, version); err != nil {
			return errors.Wrap(err, "failed to create version record")
		}

		if _, err := gorm.G[Application](tx).Where("id = ?", app.ID).Update(ctx, "current_version_id", version.ID); err != nil {
			return errors.Wrap(err, "failed to update current version id")
		}

		return nil
	}); err != nil {
		return errors.Wrap(err, "failed to create application with default version")
	}

	return nil
}

func UpdateApplication(ctx context.Context, name string, app *Application) error {
	_, err := gorm.G[Application](db).Where("name = ?", name).Updates(ctx, *app)
	if err != nil {
		return errors.Wrap(err, "failed to update application")
	}

	return nil
}

func DeleteApplication(ctx context.Context, name string) error {
	_, err := gorm.G[Application](db).Where("name = ?", name).Delete(ctx)
	if err != nil {
		return errors.Wrap(err, "failed to delete application")
	}

	return nil
}

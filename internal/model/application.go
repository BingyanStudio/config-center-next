package model

import (
	"context"
	"time"

	"github.com/go-playground/errors/v5"
	"github.com/sirupsen/logrus"
	"gorm.io/gorm"
)

type Application struct {
	ID               uint `gorm:"primarykey"`
	CreatedAt        time.Time
	UpdatedAt        time.Time
	Name             string `gorm:"type:varchar(63);unique;not null"`
	CurrentVersionID *uint  `gorm:"index"`
	AllowExternal    bool   `gorm:"not null"`
	K8sNamespace     string `gorm:"type:varchar(63);not null"`
	K8sDeployment    string `gorm:"type:varchar(63);not null"`
	Comment          string `gorm:"not null"`

	// for association only, never read or written
	Versions []Version `gorm:"constraint:OnDelete:CASCADE;"`
	Schemas  []Schema  `gorm:"constraint:OnDelete:CASCADE;"`
}

func GetApplications(ctx context.Context, fliter QueryFilter) ([]Application, error) {
	apps, err := BuildQuery[Application](db, fliter).Find(ctx)
	if err != nil {
		return nil, errors.Wrap(err, "failed to get application")
	}
	return apps, nil
}

func GetApplicationByName(ctx context.Context, name string) (*Application, error) {
	app, err := gorm.G[Application](db).Where("name = ?", name).First(ctx)
	if err != nil {
		return nil, errors.Wrap(err, "failed to get application by name")
	}
	return &app, nil
}

func GetApplicationByID(ctx context.Context, id uint) (*Application, error) {
	app, err := gorm.G[Application](db).Where("id = ?", id).First(ctx)
	if err != nil {
		return nil, errors.Wrap(err, "failed to get application by id")
	}
	return &app, nil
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

func UpdateApplication(ctx context.Context, id uint, d map[string]any) error {
	err := db.WithContext(ctx).Model(&Application{}).Where("id = ?", id).Updates(d).Error
	if err != nil {
		return errors.Wrap(err, "failed to update application")
	}

	return nil
}

func DeleteApplication(ctx context.Context, id uint) error {
	_, err := gorm.G[Application](db).Where("id = ?", id).Delete(ctx)
	if err != nil {
		return errors.Wrap(err, "failed to delete application")
	}

	return nil
}

func TouchApplicationUpdatedAt(ctx context.Context, appID uint) {
	if err := db.WithContext(ctx).Model(&Application{}).
		Where("id = ?", appID).
		UpdateColumn("updated_at", time.Now()).Error; err != nil {
		logrus.Errorf("touch application updated_at failed: %v", err)
	}
}

package model

import (
	"context"
	"time"

	"github.com/go-playground/errors/v5"
	"gorm.io/gorm"
)

type Application struct {
	ID                 uint      `json:"-" gorm:"primarykey"`
	CreatedAt          time.Time `json:"created_at"`
	UpdatedAt          time.Time `json:"updated_at"`
	Name               string    `json:"name" gorm:"unique"`
	CurrentVersionName *string   `json:"current_version_name"`
	Comment            *string   `json:"comment"`
	Versions           []Version `json:"-" gorm:"constraint:OnDelete:CASCADE;"` // for association only, never read or written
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

func CreateApplication(ctx context.Context, app *Application) error {
	if err := db.Transaction(func(tx *gorm.DB) error {
		if err := gorm.G[Application](db).Create(ctx, app); err != nil {
			return errors.Wrap(err, "failed to create application record")
		}

		version := &Version{
			ApplicationID: app.ID,
			Name:          *app.CurrentVersionName,
		}
		if err := gorm.G[Version](db).Create(ctx, version); err != nil {
			return errors.Wrap(err, "failed to create version record")
		}

		return nil
	}); err != nil {
		return errors.Wrap(err, "failed to create application")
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

package model

import (
	"context"

	"github.com/pkg/errors"
	"gorm.io/gorm"
)

type Application struct {
	gorm.Model

	Name                 string
	CurrentVersionNumber uint
	Versions             []Version
}

func GetApplication(ctx context.Context, name string) (*Application, error) {
	app, err := gorm.G[Application](db).Where("name = ?", name).First(ctx)
	if err == gorm.ErrRecordNotFound {
		return nil, nil
	}
	if err != nil {
		return nil, errors.Wrap(err, "failed to get application")
	}
	return &app, err
}

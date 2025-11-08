package model

import (
	"context"

	"github.com/go-playground/errors/v5"
	"gorm.io/gorm"
)

type Version struct {
	gorm.Model
	ApplicationID uint

	VersionNumber uint
	Comment       string
	Configs       []Config
}

func GetVersion(ctx context.Context, applicationID uint, versionNumber uint) (*Version, error) {
	version, err := gorm.G[Version](db).Where("application_id = ? AND version_number = ?", applicationID, versionNumber).First(ctx)
	if err == gorm.ErrRecordNotFound {
		return nil, nil
	}
	if err != nil {
		return nil, errors.Wrap(err, "failed to get version")
	}
	return &version, nil
}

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
	VersionNumber uint      `json:"version_number"`
	Comment       string    `json:"comment"`
	Configs       []Config  // for association only, never read or written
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

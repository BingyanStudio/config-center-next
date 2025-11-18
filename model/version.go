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
	Comment       string    `json:"comment"`
	Configs       []Config  `json:"-" gorm:"constraint:OnDelete:CASCADE;"` // for association only, never read or written
}

func GetVersion(ctx context.Context, applicationID uint, name string) (*Version, error) {
	version, err := gorm.G[Version](db).Where("application_id = ? AND name = ?", applicationID, name).First(ctx)
	if err != nil {
		return nil, errors.Wrap(err, "failed to get version")
	}
	return &version, nil
}

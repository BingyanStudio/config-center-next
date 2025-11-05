package model

import "gorm.io/gorm"

type Version struct {
	gorm.Model
	ApplicationID uint

	VersionNumber uint
	Comment       string
	Configs       []Config
}

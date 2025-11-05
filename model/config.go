package model

import "gorm.io/gorm"

type Config struct {
	gorm.Model
	VersionID uint

	Name    string
	Value   string
	Comment string
}

package model

import (
	"github.com/go-playground/errors/v5"

	"gorm.io/driver/postgres"
	"gorm.io/gorm"
)

var db *gorm.DB

func InitDB(dsn string) (err error) {
	db, err = gorm.Open(postgres.Open(dsn), &gorm.Config{TranslateError: true})
	if err != nil {
		return errors.Wrap(err, "fail to connect db")
	}

	err = db.AutoMigrate(&Application{}, &Version{}, &Schema{}, &Config{}, &MCPAPIKey{})
	if err != nil {
		return errors.Wrap(err, "fail to migrate db")
	}
	return nil
}

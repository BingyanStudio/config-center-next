package model

import (
	"github.com/BingyanStudio/config-center-next/config"
	"github.com/sirupsen/logrus"
)

func init() {
	err := InitDB(config.C.DSN)
	if err != nil {
		logrus.Fatal(err)
	}
}

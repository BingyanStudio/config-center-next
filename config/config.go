package config

import (
	"os"

	"github.com/sirupsen/logrus"
)

type AppConfig struct {
	DSN   string
	Debug bool
}

var C AppConfig

func init() {
	_, debug := os.LookupEnv("DEBUG")
	C = AppConfig{
		DSN:   os.Getenv("DSN"),
		Debug: debug,
	}
	if C.DSN == "" {
		logrus.Fatalf("missing env: %+v", C)
	}
}

package config

import (
	"os"

	"github.com/sirupsen/logrus"
)

type AppConfig struct {
	DSN             string
	OidcID          string
	OidcSecret      string
	OidcRedirectURL string
	JwtSecret       []byte
	Debug           bool
}

var C AppConfig

func init() {
	_, debug := os.LookupEnv("DEBUG")
	C = AppConfig{
		DSN:             os.Getenv("DSN"),
		OidcID:          os.Getenv("OIDC_ID"),
		OidcSecret:      os.Getenv("OIDC_SECRET"),
		OidcRedirectURL: os.Getenv("OIDC_REDIRECT_URL"),
		JwtSecret:       []byte(os.Getenv("JWT_SECRET")),
		Debug:           debug,
	}
	if C.DSN == "" || C.OidcID == "" || C.OidcSecret == "" || C.OidcRedirectURL == "" || len(C.JwtSecret) == 0 {
		logrus.Fatalf("missing env: %+v", C)
	}
}

package config

import (
	"os"

	"github.com/go-playground/validator/v10"
	"github.com/sirupsen/logrus"
)

type AppConfig struct {
	DSN             string `validate:"required"`
	OidcIssuer      string `validate:"required,url"`
	OidcID          string `validate:"required"`
	OidcSecret      string `validate:"required"`
	OidcRedirectURL string `validate:"required"`
	JwtSecret       []byte `validate:"required,min=1"`
	Debug           bool
	EnableMCP       bool
}

var C AppConfig

func init() {
	_, debug := os.LookupEnv("DEBUG")
	_, enableMCP := os.LookupEnv("ENABLE_MCP")
	C = AppConfig{
		DSN:             os.Getenv("DSN"),
		OidcIssuer:      os.Getenv("OIDC_ISSUER"),
		OidcID:          os.Getenv("OIDC_ID"),
		OidcSecret:      os.Getenv("OIDC_SECRET"),
		OidcRedirectURL: os.Getenv("OIDC_REDIRECT_URL"),
		JwtSecret:       []byte(os.Getenv("JWT_SECRET")),
		Debug:           debug,
		EnableMCP:       enableMCP,
	}

	v := validator.New()

	if err := v.Struct(C); err != nil {
		logrus.Fatalf("failed to validate config: \n%v", err)
	}

	if len(C.JwtSecret) < 32 {
		logrus.Warn("jwt secret length less than 32")
	}
}

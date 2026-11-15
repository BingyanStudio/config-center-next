package middleware

import (
	"github.com/BingyanStudio/config-center-next/internal/config"
	"github.com/BingyanStudio/config-center-next/internal/utils/oidc"
	"github.com/golang-jwt/jwt/v5"
	echojwt "github.com/labstack/echo-jwt/v5"
	"github.com/labstack/echo/v5"
)

func AdminAuth() echo.MiddlewareFunc {
	return echojwt.WithConfig(echojwt.Config{
		NewClaimsFunc: func(c *echo.Context) jwt.Claims { return new(oidc.Claims) },
		SigningKey:    config.C.JwtSecret,
		SigningMethod: "HS256",
	})
}

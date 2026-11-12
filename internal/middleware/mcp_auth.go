package middleware

import (
	"strings"

	"github.com/BingyanStudio/config-center-next/internal/controller/param"
	"github.com/BingyanStudio/config-center-next/internal/service"
	"github.com/labstack/echo/v5"
)

func MCPAuth() echo.MiddlewareFunc {
	return func(next echo.HandlerFunc) echo.HandlerFunc {
		return func(c *echo.Context) error {
			values := c.Request().Header.Values("Authorization")
			if len(values) != 1 {
				return param.ServiceError(c, &service.Error{Kind: service.KindUnauthenticated, Message: "invalid API key"})
			}
			scheme, key, ok := strings.Cut(values[0], " ")
			if !ok || !strings.EqualFold(scheme, "Bearer") {
				return param.ServiceError(c, &service.Error{Kind: service.KindUnauthenticated, Message: "invalid API key"})
			}
			if err := service.AuthenticateMCPAPIKey(c.Request().Context(), key); err != nil {
				return param.ServiceError(c, err)
			}
			return next(c)
		}
	}
}

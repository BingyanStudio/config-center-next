package middleware

import (
	"github.com/BingyanStudio/config-center-next/internal/controller/param"
	"github.com/BingyanStudio/config-center-next/internal/service"
	"github.com/BingyanStudio/config-center-next/internal/utils"
	"github.com/labstack/echo/v5"
)

func AccessControl() echo.MiddlewareFunc {
	return func(next echo.HandlerFunc) echo.HandlerFunc {
		return func(c *echo.Context) error {
			clientIP := c.RealIP()

			if utils.IsInternalIP(clientIP) {
				c.Set("from_cluster", true)
				return next(c)
			}

			appName := c.Param("app_name")
			if err := service.CheckExternalAccess(c.Request().Context(), appName); err != nil {
				return param.ServiceError(c, err)
			}

			c.Set("from_cluster", false)
			return next(c)
		}
	}
}

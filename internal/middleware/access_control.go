package middleware

import (
	"github.com/BingyanStudio/config-center-next/internal/controller/param"
	"github.com/BingyanStudio/config-center-next/internal/model"
	"github.com/BingyanStudio/config-center-next/internal/utils"
	"github.com/go-playground/errors/v5"
	"github.com/labstack/echo/v5"
	"gorm.io/gorm"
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
			app, err := model.GetApplicationByName(c.Request().Context(), appName)
			if errors.Cause(err) == gorm.ErrRecordNotFound {
				return param.Error(c, 403, "access denied", nil)
			}
			if err != nil {
				return param.Error(c, 500, "", nil)
			}

			if !app.AllowExternal {
				return param.Error(c, 403, "access denied", nil)
			}

			c.Set("from_cluster", false)
			return next(c)
		}
	}
}

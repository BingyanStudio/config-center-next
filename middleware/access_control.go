package middleware

import (
	"github.com/BingyanStudio/config-center-next/model"
	"github.com/BingyanStudio/config-center-next/utils"
	"github.com/go-playground/errors/v5"
	"github.com/labstack/echo/v4"
	"gorm.io/gorm"
)

func AccessControl() echo.MiddlewareFunc {
	return func(next echo.HandlerFunc) echo.HandlerFunc {
		return func(c echo.Context) error {
			clientIP := c.RealIP()

			if utils.IsInternalIP(clientIP) {
				return next(c)
			}

			appName := c.Param("app_name")
			app, err := model.GetApplicationByName(c.Request().Context(), appName)
			if errors.Cause(err) == gorm.ErrRecordNotFound {
				return c.NoContent(404)
			}
			if err != nil {
				return c.NoContent(500)
			}

			if !*app.AllowExternal {
				return c.NoContent(403)
			}

			return next(c)
		}
	}
}

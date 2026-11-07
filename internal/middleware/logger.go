package middleware

import (
	"github.com/labstack/echo/v5"
	"github.com/labstack/echo/v5/middleware"
	"github.com/sirupsen/logrus"
)

func Logger() echo.MiddlewareFunc {
	return middleware.RequestLoggerWithConfig(middleware.RequestLoggerConfig{
		LogURI:      true,
		LogStatus:   true,
		LogRemoteIP: true,
		LogMethod:   true,
		LogValuesFunc: func(c *echo.Context, v middleware.RequestLoggerValues) error {
			fields := logrus.Fields{
				"method": v.Method,
				"uri":    v.URI,
				"status": v.Status,
				"ip":     c.RealIP(),
			}

			if v.Error != nil {
				logrus.WithFields(fields).Error(v.Error)
			} else {
				logrus.WithFields(fields).Info("handling request")
			}

			return nil
		},
	})
}

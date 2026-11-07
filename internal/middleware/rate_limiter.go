package middleware

import (
	"time"

	"github.com/BingyanStudio/config-center-next/internal/controller/param"
	"github.com/labstack/echo/v5"
	"github.com/labstack/echo/v5/middleware"
)

func LoginRateLimiter() echo.MiddlewareFunc {
	return middleware.RateLimiterWithConfig(middleware.RateLimiterConfig{
		Skipper: middleware.DefaultSkipper,
		Store: middleware.NewRateLimiterMemoryStoreWithConfig(
			middleware.RateLimiterMemoryStoreConfig{
				Rate:      1,
				Burst:     5,
				ExpiresIn: 3 * time.Minute,
			},
		),
		IdentifierExtractor: func(c *echo.Context) (string, error) {
			return c.RealIP(), nil
		},
		ErrorHandler: func(c *echo.Context, err error) error {
			return param.Error(c, 429, "too many login attempts, please try again later", nil)
		},
	})
}

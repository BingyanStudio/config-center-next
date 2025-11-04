package main

import (
	"github.com/BingyanStudio/config-center-next/middleware"
	"github.com/labstack/echo/v4"
	"github.com/sirupsen/logrus"
)

func main() {
	e := echo.New()

	e.Use(middleware.Logger())

	e.GET("/health", func(c echo.Context) error {
		return c.String(200, "ok")
	})

	logrus.Fatal(e.Start(":8080"))
}

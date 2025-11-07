package param

import (
	"github.com/labstack/echo/v4"
	"github.com/sirupsen/logrus"
)

type Response struct {
	Code    int    `json:"code"`
	Message string `json:"message"`
	Data    any    `json:"data"`
}

func Ok(c echo.Context, data any) error {
	return c.JSON(200, Response{Code: 200, Message: "ok", Data: data})
}

func Error(c echo.Context, code int, message string, err error) error {
	if err != nil {
		logrus.Error(err)
	}
	return c.JSON(code, Response{Code: code, Message: message})
}

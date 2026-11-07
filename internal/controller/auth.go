package controller

import (
	"github.com/BingyanStudio/config-center-next/internal/controller/param"
	"github.com/BingyanStudio/config-center-next/internal/utils/auth"
	"github.com/labstack/echo/v5"
)

func Login(c *echo.Context) error {
	var req param.LoginRequest
	if err := c.Bind(&req); err != nil {
		return param.Error(c, 400, "", nil)
	}
	if err := c.Validate(&req); err != nil {
		return param.Error(c, 400, "", nil)
	}

	token, err := auth.GetToken(req.Code)
	if err != nil {
		return param.Error(c, 401, "", nil)
	}

	return param.Ok(c, token)
}

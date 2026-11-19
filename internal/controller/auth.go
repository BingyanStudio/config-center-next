package controller

import (
	"github.com/BingyanStudio/config-center-next/internal/config"
	"github.com/BingyanStudio/config-center-next/internal/controller/param"
	"github.com/BingyanStudio/config-center-next/internal/service"
	"github.com/labstack/echo/v5"
)

func Login(c *echo.Context) error {
	var req param.LoginRequest
	if err := c.Bind(&req); err != nil {
		return param.Error(c, 400, "", nil)
	}

	token, err := service.Login(c.Request().Context(), req.Code, req.CodeVerifier)
	if err != nil {
		return param.ServiceError(c, err)
	}

	return param.Ok(c, token)
}

func GetOidcConfig(c *echo.Context) error {
	return param.Ok(c, param.GetOidcConfigResponse{
		Authority:   config.C.OidcIssuer,
		RedirectUri: config.C.OidcRedirectURL,
		ClientId:    config.C.OidcID,
	})
}

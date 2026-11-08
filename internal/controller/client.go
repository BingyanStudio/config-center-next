package controller

import (
	"github.com/BingyanStudio/config-center-next/internal/controller/param"
	"github.com/BingyanStudio/config-center-next/internal/service"
	"github.com/labstack/echo/v5"
)

func ClientGetConfigs(c *echo.Context) error {
	configs, err := service.GetCurrentConfigs(c.Request().Context(), c.Param("app_name"))
	if err != nil {
		return param.ServiceError(c, err)
	}
	resp := make([]param.GetConfigResponse, 0, len(configs))
	for _, config := range configs {
		resp = append(resp, *param.ToGetConfigResponse(config))
	}
	return param.Ok(c, resp)
}

func ClientGetConfig(c *echo.Context) error {
	config, err := service.GetCurrentConfigInfo(c.Request().Context(), c.Param("app_name"), c.Param("config_name"))
	if err != nil {
		return param.ServiceError(c, err)
	}
	return param.Ok(c, param.ToGetConfigResponse(*config))
}

func ClientGetConfigRaw(c *echo.Context) error {
	config, err := service.GetCurrentConfig(c.Request().Context(), c.Param("app_name"), c.Param("config_name"))
	if err != nil {
		return param.ServiceError(c, err)
	}
	return c.String(200, config.Value)
}

func ClientRestartApplication(c *echo.Context) error {
	// only allow restart requests from cluster
	if !c.Get("from_cluster").(bool) {
		return param.Error(c, 403, "access denied", nil)
	}
	if err := service.RestartApplicationByName(c.Request().Context(), c.Param("app_name")); err != nil {
		return param.ServiceError(c, err)
	}
	return param.Ok(c, nil)
}

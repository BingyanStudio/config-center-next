package controller

import (
	"github.com/BingyanStudio/config-center-next/controller/param"
	"github.com/BingyanStudio/config-center-next/model"
	"github.com/labstack/echo/v4"
)

func ClientGetConfigs(c echo.Context) error {
	app_name := c.Param("app_name")
	app, err := model.GetApplication(c.Request().Context(), app_name)
	if app == nil {
		return param.Error(c, 404, "application not found", nil)
	}
	if err != nil {
		return param.Error(c, 500, "", err)
	}

	current_version, err := model.GetVersion(c.Request().Context(), app.ID, app.CurrentVersionNumber)
	if current_version == nil {
		return param.Error(c, 404, "version not found", nil)
	}
	if err != nil {
		return param.Error(c, 500, "", err)
	}

	configs, err := model.GetConfigs(c.Request().Context(), current_version.ID)
	if err != nil {
		return param.Error(c, 500, "", err)
	}
	return param.Ok(c, configs)
}

func ClientGetConfig(c echo.Context) error {
	app_name := c.Param("app_name")
	app, err := model.GetApplication(c.Request().Context(), app_name)
	if app == nil {
		return param.Error(c, 404, "application not found", nil)
	}
	if err != nil {
		return param.Error(c, 500, "", err)
	}

	current_version, err := model.GetVersion(c.Request().Context(), app.ID, app.CurrentVersionNumber)
	if current_version == nil {
		return param.Error(c, 404, "version not found", nil)
	}
	if err != nil {
		return param.Error(c, 500, "", err)
	}

	config_name := c.Param("config_name")
	config, err := model.GetConfig(c.Request().Context(), current_version.ID, config_name)
	if config == nil {
		return param.Error(c, 404, "config not found", nil)
	}
	if err != nil {
		return param.Error(c, 500, "", err)
	}
	return param.Ok(c, config)
}

func ClientGetConfigRaw(c echo.Context) error {
	app_name := c.Param("app_name")
	app, err := model.GetApplication(c.Request().Context(), app_name)
	if app == nil {
		return param.Error(c, 404, "application not found", nil)
	}
	if err != nil {
		return param.Error(c, 500, "", err)
	}

	current_version, err := model.GetVersion(c.Request().Context(), app.ID, app.CurrentVersionNumber)
	if current_version == nil {
		return param.Error(c, 404, "version not found", nil)
	}
	if err != nil {
		return param.Error(c, 500, "", err)
	}

	config_name := c.Param("config_name")
	config, err := model.GetConfig(c.Request().Context(), current_version.ID, config_name)
	if config == nil {
		return param.Error(c, 404, "config not found", nil)
	}
	if err != nil {
		return param.Error(c, 500, "", err)
	}
	return c.String(200, config.Value)
}

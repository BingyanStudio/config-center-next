package controller

import (
	"github.com/BingyanStudio/config-center-next/controller/param"
	"github.com/BingyanStudio/config-center-next/model"
	"github.com/go-playground/errors/v5"
	"github.com/labstack/echo/v4"
	"gorm.io/gorm"
)

func ClientGetConfigs(c echo.Context) error {
	appName := c.Param("app_name")
	app, err := model.GetApplication(c.Request().Context(), appName)
	if errors.Cause(err) == gorm.ErrRecordNotFound {
		return param.Error(c, 404, "application not found", nil)
	}
	if err != nil {
		return param.Error(c, 500, "", err)
	}

	currentVersion, err := model.GetVersion(c.Request().Context(), app.ID, *app.CurrentVersionNumber)
	if errors.Cause(err) == gorm.ErrRecordNotFound {
		return param.Error(c, 404, "version not found", nil)
	}
	if err != nil {
		return param.Error(c, 500, "", err)
	}

	configs, err := model.GetConfigs(c.Request().Context(), currentVersion.ID)
	if err != nil {
		return param.Error(c, 500, "", err)
	}

	return param.Ok(c, configs)
}

func ClientGetConfig(c echo.Context) error {
	appName := c.Param("app_name")
	app, err := model.GetApplication(c.Request().Context(), appName)
	if errors.Cause(err) == gorm.ErrRecordNotFound {
		return param.Error(c, 404, "application not found", nil)
	}
	if err != nil {
		return param.Error(c, 500, "", err)
	}

	currentVersion, err := model.GetVersion(c.Request().Context(), app.ID, *app.CurrentVersionNumber)
	if errors.Cause(err) == gorm.ErrRecordNotFound {
		return param.Error(c, 404, "version not found", nil)
	}
	if err != nil {
		return param.Error(c, 500, "", err)
	}

	configName := c.Param("config_name")
	config, err := model.GetConfig(c.Request().Context(), currentVersion.ID, configName)
	if errors.Cause(err) == gorm.ErrRecordNotFound {
		return param.Error(c, 404, "config not found", nil)
	}
	if err != nil {
		return param.Error(c, 500, "", err)
	}
	return param.Ok(c, config)
}

func ClientGetConfigRaw(c echo.Context) error {
	appName := c.Param("app_name")
	app, err := model.GetApplication(c.Request().Context(), appName)
	if errors.Cause(err) == gorm.ErrRecordNotFound {
		return param.Error(c, 404, "application not found", nil)
	}
	if err != nil {
		return param.Error(c, 500, "", err)
	}

	currentVersion, err := model.GetVersion(c.Request().Context(), app.ID, *app.CurrentVersionNumber)
	if errors.Cause(err) == gorm.ErrRecordNotFound {
		return param.Error(c, 404, "version not found", nil)
	}
	if err != nil {
		return param.Error(c, 500, "", err)
	}

	configName := c.Param("config_name")
	config, err := model.GetConfig(c.Request().Context(), currentVersion.ID, configName)
	if errors.Cause(err) == gorm.ErrRecordNotFound {
		return param.Error(c, 404, "config not found", nil)
	}
	if err != nil {
		return param.Error(c, 500, "", err)
	}

	return c.String(200, config.Value)
}

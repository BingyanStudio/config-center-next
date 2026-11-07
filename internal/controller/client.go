package controller

import (
	"github.com/BingyanStudio/config-center-next/internal/controller/param"
	"github.com/BingyanStudio/config-center-next/internal/model"
	"github.com/BingyanStudio/config-center-next/internal/utils/k8s"
	"github.com/go-playground/errors/v5"
	"github.com/labstack/echo/v5"
	"gorm.io/gorm"
)

func ClientGetConfigs(c *echo.Context) error {
	appName := c.Param("app_name")
	app, err := model.GetApplicationByName(c.Request().Context(), appName)
	if errors.Cause(err) == gorm.ErrRecordNotFound {
		return param.Error(c, 404, "application not exist", nil)
	}
	if err != nil {
		return param.Error(c, 500, "", err)
	}

	currentVersion, err := model.GetVersionByID(c.Request().Context(), *app.CurrentVersionID)
	if errors.Cause(err) == gorm.ErrRecordNotFound {
		return param.Error(c, 404, "version not exist", nil)
	}
	if err != nil {
		return param.Error(c, 500, "", err)
	}

	configs, err := model.GetConfigs(c.Request().Context(), currentVersion.ID, model.QueryFilter{Limit: -1})
	if err != nil {
		return param.Error(c, 500, "", err)
	}

	resp := []param.GetConfigResponse{}
	for _, config := range configs {
		res, err := param.ToGetConfigResponse(c.Request().Context(), config)
		if err != nil {
			return param.Error(c, 500, "", err)
		}
		resp = append(resp, *res)
	}

	return param.Ok(c, resp)
}

func ClientGetConfig(c *echo.Context) error {
	appName := c.Param("app_name")
	app, err := model.GetApplicationByName(c.Request().Context(), appName)
	if errors.Cause(err) == gorm.ErrRecordNotFound {
		return param.Error(c, 404, "application not exist", nil)
	}
	if err != nil {
		return param.Error(c, 500, "", err)
	}

	currentVersion, err := model.GetVersionByID(c.Request().Context(), *app.CurrentVersionID)
	if errors.Cause(err) == gorm.ErrRecordNotFound {
		return param.Error(c, 404, "version not exist", nil)
	}
	if err != nil {
		return param.Error(c, 500, "", err)
	}

	configName := c.Param("config_name")
	config, err := model.GetVersionConfigByName(c.Request().Context(), currentVersion.ID, configName)
	if errors.Cause(err) == gorm.ErrRecordNotFound {
		return param.Error(c, 404, "config not exist", nil)
	}
	if err != nil {
		return param.Error(c, 500, "", err)
	}

	resp, err := param.ToGetConfigResponse(c.Request().Context(), *config)
	if err != nil {
		return param.Error(c, 500, "", err)
	}

	return param.Ok(c, resp)
}

func ClientGetConfigRaw(c *echo.Context) error {
	appName := c.Param("app_name")
	app, err := model.GetApplicationByName(c.Request().Context(), appName)
	if errors.Cause(err) == gorm.ErrRecordNotFound {
		return param.Error(c, 404, "application not exist", nil)
	}
	if err != nil {
		return param.Error(c, 500, "", err)
	}

	currentVersion, err := model.GetVersionByID(c.Request().Context(), *app.CurrentVersionID)
	if errors.Cause(err) == gorm.ErrRecordNotFound {
		return param.Error(c, 404, "version not exist", nil)
	}
	if err != nil {
		return param.Error(c, 500, "", err)
	}

	configName := c.Param("config_name")
	config, err := model.GetVersionConfigByName(c.Request().Context(), currentVersion.ID, configName)
	if errors.Cause(err) == gorm.ErrRecordNotFound {
		return param.Error(c, 404, "config not exist", nil)
	}
	if err != nil {
		return param.Error(c, 500, "", err)
	}

	return c.String(200, config.Value)
}

func ClientRestartApplication(c *echo.Context) error {
	// only allow restart requests from cluster
	if !c.Get("from_cluster").(bool) {
		return param.Error(c, 403, "access denied", nil)
	}

	appName := c.Param("app_name")
	app, err := model.GetApplicationByName(c.Request().Context(), appName)
	if errors.Cause(err) == gorm.ErrRecordNotFound {
		return param.Error(c, 404, "application not exist", nil)
	}
	if err != nil {
		return param.Error(c, 500, "", err)
	}

	if app.K8sNamespace == "" || app.K8sDeployment == "" {
		return param.Error(c, 400, "application is not associated with a k8s deployment", nil)
	}

	err = k8s.RestartDeployment(c.Request().Context(), app.K8sNamespace, app.K8sDeployment)
	if err != nil {
		return param.Error(c, 500, "", err)
	}

	return param.Ok(c, nil)
}

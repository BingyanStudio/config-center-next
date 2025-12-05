package controller

import (
	"github.com/BingyanStudio/config-center-next/controller/param"
	"github.com/BingyanStudio/config-center-next/model"
	"github.com/BingyanStudio/config-center-next/utils"
	"github.com/go-playground/errors/v5"
	"github.com/labstack/echo/v4"
	"gorm.io/gorm"
)

func GetConfigs(c echo.Context) error {
	appName := c.Param("app_name")
	app, err := model.GetApplication(c.Request().Context(), appName)
	if errors.Cause(err) == gorm.ErrRecordNotFound {
		return param.Error(c, 404, "application not exist", nil)
	}
	if err != nil {
		return param.Error(c, 500, "", err)
	}

	versionName := c.Param("version_name")
	version, err := model.GetVersionByName(c.Request().Context(), app.ID, versionName)
	if errors.Cause(err) == gorm.ErrRecordNotFound {
		return param.Error(c, 404, "version not exist", nil)
	}
	if err != nil {
		return param.Error(c, 500, "", err)
	}

	configs, err := model.GetConfigs(c.Request().Context(), version.ID)
	if err != nil {
		return param.Error(c, 500, "", err)
	}

	return param.Ok(c, configs)
}

func CreateConfig(c echo.Context) error {
	var req param.CreateConfigRequest
	if err := c.Bind(&req); err != nil {
		return param.Error(c, 400, "", nil)
	}
	if err := c.Validate(&req); err != nil {
		return param.Error(c, 400, "", nil)
	}
	if req.Type == "" {
		req.Type = "str"
	}
	if !utils.IsValidConfigType(req.Type) {
		return param.Error(c, 400, "config type is not valid", nil)
	}

	appName := c.Param("app_name")
	app, err := model.GetApplication(c.Request().Context(), appName)
	if errors.Cause(err) == gorm.ErrRecordNotFound {
		return param.Error(c, 404, "application not exist", nil)
	}
	if err != nil {
		return param.Error(c, 500, "", err)
	}

	versionName := c.Param("version_name")
	version, err := model.GetVersionByName(c.Request().Context(), app.ID, versionName)
	if errors.Cause(err) == gorm.ErrRecordNotFound {
		return param.Error(c, 404, "version not exist", nil)
	}
	if err != nil {
		return param.Error(c, 500, "", err)
	}

	_, err = model.GetConfig(c.Request().Context(), version.ID, req.Name)
	if err == nil {
		return param.Error(c, 409, "config already exist", nil)
	}
	if errors.Cause(err) != gorm.ErrRecordNotFound {
		return param.Error(c, 500, "", err)
	}

	config := &model.Config{
		VersionID: version.ID,
		Name:      req.Name,
		Type:      req.Type,
		Value:     &req.Value,
		Comment:   &req.Comment,
	}
	err = model.CreateConfig(c.Request().Context(), config)
	if err != nil {
		return param.Error(c, 500, "", err)
	}

	return param.Ok(c, nil)
}

func GetConfig(c echo.Context) error {
	appName := c.Param("app_name")
	app, err := model.GetApplication(c.Request().Context(), appName)
	if errors.Cause(err) == gorm.ErrRecordNotFound {
		return param.Error(c, 404, "application not exist", nil)
	}
	if err != nil {
		return param.Error(c, 500, "", err)
	}

	versionName := c.Param("version_name")
	version, err := model.GetVersionByName(c.Request().Context(), app.ID, versionName)
	if errors.Cause(err) == gorm.ErrRecordNotFound {
		return param.Error(c, 404, "version not exist", nil)
	}
	if err != nil {
		return param.Error(c, 500, "", err)
	}

	configName := c.Param("config_name")
	config, err := model.GetConfig(c.Request().Context(), version.ID, configName)
	if errors.Cause(err) == gorm.ErrRecordNotFound {
		return param.Error(c, 404, "config not exist", nil)
	}
	if err != nil {
		return param.Error(c, 500, "", err)
	}

	return param.Ok(c, config)
}

func UpdateConfig(c echo.Context) error {
	var req param.UpdateConfigRequest
	if err := c.Bind(&req); err != nil {
		return param.Error(c, 400, "", nil)
	}
	if err := c.Validate(&req); err != nil {
		return param.Error(c, 400, "", nil)
	}

	appName := c.Param("app_name")
	app, err := model.GetApplication(c.Request().Context(), appName)
	if errors.Cause(err) == gorm.ErrRecordNotFound {
		return param.Error(c, 404, "application not exist", nil)
	}
	if err != nil {
		return param.Error(c, 500, "", err)
	}

	versionName := c.Param("version_name")
	version, err := model.GetVersionByName(c.Request().Context(), app.ID, versionName)
	if errors.Cause(err) == gorm.ErrRecordNotFound {
		return param.Error(c, 404, "version not exist", nil)
	}
	if err != nil {
		return param.Error(c, 500, "", err)
	}

	configName := c.Param("config_name")
	config, err := model.GetConfig(c.Request().Context(), version.ID, configName)
	if errors.Cause(err) == gorm.ErrRecordNotFound {
		return param.Error(c, 404, "config not exist", nil)
	}
	if err != nil {
		return param.Error(c, 500, "", err)
	}

	// check rename
	if req.Name != "" && req.Name != config.Name {
		_, err := model.GetConfig(c.Request().Context(), version.ID, req.Name)
		if err == nil {
			return param.Error(c, 409, "config already exist", nil)
		}
		if errors.Cause(err) != gorm.ErrRecordNotFound {
			return param.Error(c, 500, "", err)
		}
	}

	config = &model.Config{
		Name:    req.Name,
		Type:    req.Type,
		Value:   req.Value,
		Comment: req.Comment,
	}
	err = model.UpdateConfig(c.Request().Context(), version.ID, configName, config)
	if err != nil {
		return param.Error(c, 500, "", err)
	}

	return param.Ok(c, nil)
}

func DeleteConfig(c echo.Context) error {
	appName := c.Param("app_name")
	app, err := model.GetApplication(c.Request().Context(), appName)
	if errors.Cause(err) == gorm.ErrRecordNotFound {
		return param.Error(c, 404, "application not exist", nil)
	}
	if err != nil {
		return param.Error(c, 500, "", err)
	}

	versionName := c.Param("version_name")
	version, err := model.GetVersionByName(c.Request().Context(), app.ID, versionName)
	if errors.Cause(err) == gorm.ErrRecordNotFound {
		return param.Error(c, 404, "version not exist", nil)
	}
	if err != nil {
		return param.Error(c, 500, "", err)
	}

	configName := c.Param("config_name")
	err = model.DeleteConfig(c.Request().Context(), version.ID, configName)
	if err != nil {
		return param.Error(c, 500, "", err)
	}

	return param.Ok(c, nil)
}

package controller

import (
	"github.com/BingyanStudio/config-center-next/controller/param"
	"github.com/BingyanStudio/config-center-next/model"
	"github.com/go-playground/errors/v5"
	"github.com/labstack/echo/v4"
	"gorm.io/gorm"
)

func GetVersions(c echo.Context) error {
	appName := c.Param("app_name")
	app, err := model.GetApplication(c.Request().Context(), appName)
	if errors.Cause(err) == gorm.ErrRecordNotFound {
		return param.Error(c, 404, "application not exist", nil)
	}
	if err != nil {
		return param.Error(c, 500, "", err)
	}

	versions, err := model.GetVersions(c.Request().Context(), app.ID)
	if err != nil {
		return param.Error(c, 500, "", err)
	}

	return param.Ok(c, versions)
}

func CreateVersion(c echo.Context) error {
	var req param.CreateVersionRequest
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

	_, err = model.GetVersionByName(c.Request().Context(), app.ID, req.Name)
	if err == nil {
		return param.Error(c, 409, "version already exist", nil)
	}
	if errors.Cause(err) != gorm.ErrRecordNotFound {
		return param.Error(c, 500, "", err)
	}

	version := &model.Version{
		ApplicationID: app.ID,
		Name:          req.Name,
		Comment:       &req.Comment,
	}
	if req.From == "" {
		err = model.CreateVersion(c.Request().Context(), version)
		if err != nil {
			return param.Error(c, 500, "", err)
		}
	} else {
		oldVersion, err := model.GetVersionByName(c.Request().Context(), app.ID, req.From)
		if errors.Cause(err) == gorm.ErrRecordNotFound {
			return param.Error(c, 404, "old version not exist", nil)
		}
		if err != nil {
			return param.Error(c, 500, "", err)
		}

		err = model.CreateVersionFromOld(c.Request().Context(), version, oldVersion)
		if err != nil {
			return param.Error(c, 500, "", err)
		}
	}

	return param.Ok(c, nil)
}

func GetVersion(c echo.Context) error {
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

	return param.Ok(c, version)
}

func UpdateVersion(c echo.Context) error {
	var req param.UpdateVersionRequest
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

	// check rename
	if req.Name != "" && req.Name != version.Name {
		_, err := model.GetVersionByName(c.Request().Context(), app.ID, req.Name)
		if err == nil {
			return param.Error(c, 409, "version already exist", nil)
		}
		if errors.Cause(err) != gorm.ErrRecordNotFound {
			return param.Error(c, 500, "", err)
		}
	}

	version = &model.Version{
		Name:    req.Name,
		Comment: req.Comment,
	}
	err = model.UpdateVersion(c.Request().Context(), app.ID, versionName, version)
	if err != nil {
		return param.Error(c, 500, "", err)
	}

	return param.Ok(c, nil)
}

func DeleteVersion(c echo.Context) error {
	appName := c.Param("app_name")
	app, err := model.GetApplication(c.Request().Context(), appName)
	if errors.Cause(err) == gorm.ErrRecordNotFound {
		return param.Error(c, 404, "application not exist", nil)
	}
	if err != nil {
		return param.Error(c, 500, "", err)
	}

	versionName := c.Param("version_name")
	err = model.DeleteVersion(c.Request().Context(), app.ID, versionName)
	if err != nil {
		return param.Error(c, 500, "", err)
	}

	return param.Ok(c, nil)
}

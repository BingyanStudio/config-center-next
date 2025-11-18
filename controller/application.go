package controller

import (
	"github.com/BingyanStudio/config-center-next/controller/param"
	"github.com/BingyanStudio/config-center-next/model"
	"github.com/go-playground/errors/v5"
	"github.com/labstack/echo/v4"
	"gorm.io/gorm"
)

func GetApplications(c echo.Context) error {
	apps, err := model.GetApplications(c.Request().Context())
	if err != nil {
		return param.Error(c, 500, "", err)
	}

	return param.Ok(c, apps)
}

func CreateApplication(c echo.Context) error {
	var req param.CreateApplicationRequest
	if err := c.Bind(&req); err != nil {
		return param.Error(c, 400, "", nil)
	}
	if err := c.Validate(&req); err != nil {
		return param.Error(c, 400, "", nil)
	}

	app := &model.Application{
		Name:               req.Name,
		CurrentVersionName: &req.CurrentVersionName,
		Comment:            &req.Comment,
	}
	err := model.CreateApplication(c.Request().Context(), app)
	if errors.Cause(err) == gorm.ErrDuplicatedKey {
		return param.Error(c, 409, "application already exist", nil)
	}
	if err != nil {
		return param.Error(c, 500, "", err)
	}

	return param.Ok(c, nil)
}

func GetApplication(c echo.Context) error {
	appName := c.Param("app_name")
	app, err := model.GetApplication(c.Request().Context(), appName)
	if errors.Cause(err) == gorm.ErrRecordNotFound {
		return param.Error(c, 404, "application not exist", nil)
	}
	if err != nil {
		return param.Error(c, 500, "", nil)
	}

	return param.Ok(c, app)
}

func UpdateApplication(c echo.Context) error {
	appName := c.Param("app_name")
	var req param.UpdateApplicationRequest
	if err := c.Bind(&req); err != nil {
		return param.Error(c, 400, "", nil)
	}
	if err := c.Validate(&req); err != nil {
		return param.Error(c, 400, "", nil)
	}

	_, err := model.GetApplication(c.Request().Context(), appName)
	if errors.Cause(err) == gorm.ErrRecordNotFound {
		return param.Error(c, 404, "application not exist", nil)
	}
	if err != nil {
		return param.Error(c, 500, "", nil)
	}

	app := &model.Application{
		Name:               req.Name,
		CurrentVersionName: req.CurrentVersionName,
		Comment:            req.Comment,
	}
	err = model.UpdateApplication(c.Request().Context(), appName, app)
	if errors.Cause(err) == gorm.ErrDuplicatedKey {
		return param.Error(c, 409, "application already exist", nil)
	}
	if err != nil {
		return param.Error(c, 500, "", err)
	}

	return param.Ok(c, nil)
}

func DeleteApplication(c echo.Context) error {
	appName := c.Param("app_name")
	err := model.DeleteApplication(c.Request().Context(), appName)
	if errors.Cause(err) == gorm.ErrRecordNotFound {
		return param.Error(c, 404, "application not exist", nil)
	}
	if err != nil {
		return param.Error(c, 500, "", err)
	}

	return param.Ok(c, nil)
}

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

	resp := []param.GetApplicationResponse{}
	for _, app := range apps {
		res := param.GetApplicationResponse{
			CreatedAt: app.CreatedAt,
			UpdatedAt: app.UpdatedAt,
			Name:      app.Name,
		}
		if app.Comment != nil {
			res.Comment = *app.Comment
		} else {
			res.Comment = ""
		}

		if app.CurrentVersionID != nil {
			version, err := model.GetVersionByID(c.Request().Context(), *app.CurrentVersionID)
			if err != nil {
				return param.Error(c, 500, "", err)
			}
			res.CurrentVersionName = &version.Name
		} else {
			res.CurrentVersionName = nil
		}

		resp = append(resp, res)
	}

	return param.Ok(c, resp)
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
		Name:    req.Name,
		Comment: &req.Comment,
	}
	err := model.CreateApplicationWithDefaultVersion(c.Request().Context(), app, req.DefaultVersionName)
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
		return param.Error(c, 500, "", err)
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

	app, err := model.GetApplication(c.Request().Context(), appName)
	if errors.Cause(err) == gorm.ErrRecordNotFound {
		return param.Error(c, 404, "application not exist", nil)
	}
	if err != nil {
		return param.Error(c, 500, "", err)
	}

	newApp := &model.Application{
		Name:    req.Name,
		Comment: req.Comment,
	}
	if req.CurrentVersionName != "" {
		version, err := model.GetVersionByName(c.Request().Context(), app.ID, req.CurrentVersionName)
		if errors.Cause(err) == gorm.ErrRecordNotFound {
			return param.Error(c, 404, "version not exist", nil)
		}
		if err != nil {
			return param.Error(c, 500, "", err)
		}

		if app.CurrentVersionID == nil || version.ID != *app.CurrentVersionID {
			newApp.CurrentVersionID = &version.ID
		}
	}
	err = model.UpdateApplication(c.Request().Context(), appName, newApp)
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

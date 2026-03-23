package controller

import (
	"github.com/BingyanStudio/config-center-next/controller/param"
	"github.com/BingyanStudio/config-center-next/k8s"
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
		res, err := param.ToGetApplicationResponse(c.Request().Context(), &app)
		if err != nil {
			return param.Error(c, 500, "", nil)
		}
		resp = append(resp, *res)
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
		Name:          req.Name,
		AllowExternal: &req.AllowExternal,
		K8sNamespace:  &req.K8sNamespace,
		K8sDeployment: &req.K8sDeployment,
		Comment:       &req.Comment,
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

	resp, err := param.ToGetApplicationResponse(c.Request().Context(), app)
	if err != nil {
		return param.Error(c, 500, "", err)
	}

	return param.Ok(c, resp)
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
		Name:          req.Name,
		K8sNamespace:  req.K8sNamespace,
		K8sDeployment: req.K8sDeployment,
		Comment:       req.Comment,
	}
	if req.AllowExternal != nil {
		newApp.AllowExternal = req.AllowExternal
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

func RestartApplication(c echo.Context) error {
	appName := c.Param("app_name")
	app, err := model.GetApplication(c.Request().Context(), appName)
	if errors.Cause(err) == gorm.ErrRecordNotFound {
		return param.Error(c, 404, "application not exist", nil)
	}
	if err != nil {
		return param.Error(c, 500, "", err)
	}

	if *app.K8sNamespace == "" || *app.K8sDeployment == "" {
		return param.Error(c, 400, "application is not associated with a k8s deployment", nil)
	}
	err = k8s.RestartDeployment(c.Request().Context(), *app.K8sNamespace, *app.K8sDeployment)
	if err != nil {
		return param.Error(c, 500, "", err)
	}

	return param.Ok(c, nil)
}

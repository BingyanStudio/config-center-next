package controller

import (
	"github.com/BingyanStudio/config-center-next/controller/param"
	"github.com/BingyanStudio/config-center-next/model"
	"github.com/BingyanStudio/config-center-next/utils/k8s"
	"github.com/go-playground/errors/v5"
	"github.com/labstack/echo/v4"
	"gorm.io/gorm"
)

func GetApplications(c echo.Context) error {
	var req param.GetApplicationsRequest
	if err := c.Bind(&req); err != nil {
		return param.Error(c, 400, "", nil)
	}

	queryFliter, err := req.ToQueryFilter()
	if err != nil {
		// TODO: detailed information
		return param.Error(c, 400, "", nil)
	}

	apps, err := model.GetApplications(c.Request().Context(), *queryFliter)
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
	var req param.ApplicationPathParams
	if err := c.Bind(&req); err != nil {
		return param.Error(c, 400, "", nil)
	}

	app, err := model.GetApplicationByID(c.Request().Context(), req.AppID)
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
	var req param.UpdateApplicationRequest
	if err := c.Bind(&req); err != nil {
		return param.Error(c, 400, "", nil)
	}
	if err := c.Validate(&req); err != nil {
		return param.Error(c, 400, "", nil)
	}

	app, err := model.GetApplicationByID(c.Request().Context(), req.AppID)
	if errors.Cause(err) == gorm.ErrRecordNotFound {
		return param.Error(c, 404, "application not exist", nil)
	}
	if err != nil {
		return param.Error(c, 500, "", err)
	}

	d := &model.Application{
		Name:          req.Name,
		K8sNamespace:  req.K8sNamespace,
		K8sDeployment: req.K8sDeployment,
		Comment:       req.Comment,
	}
	if req.AllowExternal != nil {
		d.AllowExternal = req.AllowExternal
	}
	if req.CurrentVersionID != nil {
		version, err := model.GetApplicationVersionByID(c.Request().Context(), app.ID, *req.CurrentVersionID)
		if errors.Cause(err) == gorm.ErrRecordNotFound {
			return param.Error(c, 404, "version not exist", nil)
		}
		if err != nil {
			return param.Error(c, 500, "", err)
		}

		if app.CurrentVersionID == nil || version.ID != *app.CurrentVersionID {
			d.CurrentVersionID = &version.ID
		}
	}
	err = model.UpdateApplication(c.Request().Context(), app.ID, d)
	if errors.Cause(err) == gorm.ErrDuplicatedKey {
		return param.Error(c, 409, "application already exist", nil)
	}
	if err != nil {
		return param.Error(c, 500, "", err)
	}

	return param.Ok(c, nil)
}

func DeleteApplication(c echo.Context) error {
	var req param.ApplicationPathParams
	if err := c.Bind(&req); err != nil {
		return param.Error(c, 400, "", nil)
	}

	app, err := model.GetApplicationByID(c.Request().Context(), req.AppID)
	if errors.Cause(err) == gorm.ErrRecordNotFound {
		return param.Error(c, 404, "application not exist", nil)
	}
	if err != nil {
		return param.Error(c, 500, "", err)
	}

	err = model.DeleteApplication(c.Request().Context(), app.ID)
	if err != nil {
		return param.Error(c, 500, "", err)
	}

	return param.Ok(c, nil)
}

func RestartApplication(c echo.Context) error {
	var req param.ApplicationPathParams
	if err := c.Bind(&req); err != nil {
		return param.Error(c, 400, "", nil)
	}

	app, err := model.GetApplicationByID(c.Request().Context(), req.AppID)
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

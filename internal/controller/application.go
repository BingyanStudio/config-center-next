package controller

import (
	"github.com/BingyanStudio/config-center-next/internal/controller/param"
	"github.com/BingyanStudio/config-center-next/internal/service"
	"github.com/labstack/echo/v5"
)

func GetApplications(c *echo.Context) error {
	var req param.GetApplicationsRequest
	if err := c.Bind(&req); err != nil {
		return param.Error(c, 400, "", nil)
	}
	apps, err := service.GetApplications(c.Request().Context(), service.ApplicationListInput{
		Name:          req.Name,
		AllowExternal: req.AllowExternal,
		Options:       param.ToListOptions(req.OrderParams, req.PaginationParams),
	})
	if err != nil {
		return param.ServiceError(c, err)
	}
	resp := make([]param.GetApplicationResponse, 0, len(apps))
	for _, app := range apps {
		resp = append(resp, *param.ToGetApplicationResponse(app))
	}
	return param.Ok(c, resp)
}

func CreateApplication(c *echo.Context) error {
	var req param.CreateApplicationRequest
	if err := c.Bind(&req); err != nil {
		return param.Error(c, 400, "", nil)
	}
	err := service.CreateApplication(c.Request().Context(), service.CreateApplicationInput{
		Name:               req.Name,
		DefaultVersionName: req.DefaultVersionName,
		AllowExternal:      req.AllowExternal,
		K8sNamespace:       req.K8sNamespace,
		K8sDeployment:      req.K8sDeployment,
		Comment:            req.Comment,
	})
	if err != nil {
		return param.ServiceError(c, err)
	}
	return param.Ok(c, nil)
}

func GetApplication(c *echo.Context) error {
	var req param.ApplicationPathParams
	if err := c.Bind(&req); err != nil {
		return param.Error(c, 400, "", nil)
	}
	app, err := service.GetApplication(c.Request().Context(), req.AppID)
	if err != nil {
		return param.ServiceError(c, err)
	}
	return param.Ok(c, param.ToGetApplicationResponse(*app))
}

func UpdateApplication(c *echo.Context) error {
	var req param.UpdateApplicationRequest
	if err := c.Bind(&req); err != nil {
		return param.Error(c, 400, "", nil)
	}
	err := service.UpdateApplication(c.Request().Context(), req.AppID, service.UpdateApplicationInput{
		Name:             req.Name,
		CurrentVersionID: req.CurrentVersionID,
		AllowExternal:    req.AllowExternal,
		K8sNamespace:     req.K8sNamespace,
		K8sDeployment:    req.K8sDeployment,
		Comment:          req.Comment,
	})
	if err != nil {
		return param.ServiceError(c, err)
	}
	return param.Ok(c, nil)
}

func DeleteApplication(c *echo.Context) error {
	var req param.ApplicationPathParams
	if err := c.Bind(&req); err != nil {
		return param.Error(c, 400, "", nil)
	}
	if err := service.DeleteApplication(c.Request().Context(), req.AppID); err != nil {
		return param.ServiceError(c, err)
	}
	return param.Ok(c, nil)
}

func RestartApplication(c *echo.Context) error {
	var req param.ApplicationPathParams
	if err := c.Bind(&req); err != nil {
		return param.Error(c, 400, "", nil)
	}
	if err := service.RestartApplication(c.Request().Context(), req.AppID); err != nil {
		return param.ServiceError(c, err)
	}
	return param.Ok(c, nil)
}

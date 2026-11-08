package controller

import (
	"github.com/BingyanStudio/config-center-next/internal/controller/param"
	"github.com/BingyanStudio/config-center-next/internal/service"
	"github.com/labstack/echo/v5"
)

func GetVersions(c *echo.Context) error {
	var req param.GetVersionsRequest
	if err := c.Bind(&req); err != nil {
		return param.Error(c, 400, "", nil)
	}
	versions, err := service.GetVersions(c.Request().Context(), req.AppID, service.VersionListInput{
		Name:    req.Name,
		Options: param.ToListOptions(req.OrderParams, req.PaginationParams),
	})
	if err != nil {
		return param.ServiceError(c, err)
	}
	return param.Ok(c, versions)
}

func CreateVersion(c *echo.Context) error {
	var req param.CreateVersionRequest
	if err := c.Bind(&req); err != nil {
		return param.Error(c, 400, "", nil)
	}
	if err := service.CreateVersion(c.Request().Context(), req.AppID, service.CreateVersionInput{
		Name:          req.Name,
		Comment:       req.Comment,
		FromVersionID: req.FromVersionID,
	}); err != nil {
		return param.ServiceError(c, err)
	}
	return param.Ok(c, nil)
}

func GetVersion(c *echo.Context) error {
	var req param.VersionPathParams
	if err := c.Bind(&req); err != nil {
		return param.Error(c, 400, "", nil)
	}
	version, err := service.GetVersion(c.Request().Context(), req.AppID, req.VersionID)
	if err != nil {
		return param.ServiceError(c, err)
	}
	return param.Ok(c, version)
}

func UpdateVersion(c *echo.Context) error {
	var req param.UpdateVersionRequest
	if err := c.Bind(&req); err != nil {
		return param.Error(c, 400, "", nil)
	}
	if err := service.UpdateVersion(c.Request().Context(), req.AppID, req.VersionID, service.UpdateVersionInput{
		Name:    req.Name,
		Comment: req.Comment,
	}); err != nil {
		return param.ServiceError(c, err)
	}
	return param.Ok(c, nil)
}

func DeleteVersion(c *echo.Context) error {
	var req param.VersionPathParams
	if err := c.Bind(&req); err != nil {
		return param.Error(c, 400, "", nil)
	}
	if err := service.DeleteVersion(c.Request().Context(), req.AppID, req.VersionID); err != nil {
		return param.ServiceError(c, err)
	}
	return param.Ok(c, nil)
}

package controller

import (
	"github.com/BingyanStudio/config-center-next/internal/controller/param"
	"github.com/BingyanStudio/config-center-next/internal/service"
	"github.com/labstack/echo/v5"
)

func GetConfigs(c *echo.Context) error {
	var req param.GetConfigsRequest
	if err := c.Bind(&req); err != nil {
		return param.Error(c, 400, "", nil)
	}
	configs, err := service.GetConfigs(c.Request().Context(), req.AppID, req.VersionID, service.ConfigListInput{
		Name: req.Name, Type: req.Type, Options: param.ToListOptions(req.OrderParams, req.PaginationParams),
	})
	if err != nil {
		return param.ServiceError(c, err)
	}
	resp := make([]param.GetConfigResponse, 0, len(configs))
	for _, config := range configs {
		resp = append(resp, *param.ToGetConfigResponse(config))
	}
	return param.Ok(c, resp)
}

func CreateConfig(c *echo.Context) error {
	var req param.CreateConfigRequest
	if err := c.Bind(&req); err != nil {
		return param.Error(c, 400, "", nil)
	}
	err := service.CreateConfig(c.Request().Context(), req.AppID, req.VersionID, service.CreateConfigInput{
		Name: req.Name, Value: req.Value, Type: req.Type, SchemaID: req.SchemaID, Comment: req.Comment,
	})
	if err != nil {
		return param.ServiceError(c, err)
	}
	return param.Ok(c, nil)
}

func GetConfig(c *echo.Context) error {
	var req param.ConfigPathParams
	if err := c.Bind(&req); err != nil {
		return param.Error(c, 400, "", nil)
	}
	config, err := service.GetConfig(c.Request().Context(), req.AppID, req.VersionID, req.ConfigID)
	if err != nil {
		return param.ServiceError(c, err)
	}
	return param.Ok(c, param.ToGetConfigResponse(*config))
}

func UpdateConfig(c *echo.Context) error {
	var req param.UpdateConfigRequest
	if err := c.Bind(&req); err != nil {
		return param.Error(c, 400, "", nil)
	}
	err := service.UpdateConfig(c.Request().Context(), req.AppID, req.VersionID, req.ConfigID, service.UpdateConfigInput{
		Name: req.Name, Value: req.Value, Type: req.Type, SchemaID: req.SchemaID, Comment: req.Comment,
	})
	if err != nil {
		return param.ServiceError(c, err)
	}
	return param.Ok(c, nil)
}

func DeleteConfig(c *echo.Context) error {
	var req param.ConfigPathParams
	if err := c.Bind(&req); err != nil {
		return param.Error(c, 400, "", nil)
	}
	if err := service.DeleteConfig(c.Request().Context(), req.AppID, req.VersionID, req.ConfigID); err != nil {
		return param.ServiceError(c, err)
	}
	return param.Ok(c, nil)
}

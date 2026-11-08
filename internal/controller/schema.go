package controller

import (
	"github.com/BingyanStudio/config-center-next/internal/controller/param"
	"github.com/BingyanStudio/config-center-next/internal/service"
	"github.com/labstack/echo/v5"
)

func GetSchemas(c *echo.Context) error {
	var req param.GetSchemasRequest
	if err := c.Bind(&req); err != nil {
		return param.Error(c, 400, "", nil)
	}
	schemas, err := service.GetSchemas(c.Request().Context(), req.AppID, service.SchemaListInput{
		Name:    req.Name,
		Options: param.ToListOptions(req.OrderParams, req.PaginationParams),
	})
	if err != nil {
		return param.ServiceError(c, err)
	}
	return param.Ok(c, schemas)
}

func CreateSchema(c *echo.Context) error {
	var req param.CreateSchemaRequest
	if err := c.Bind(&req); err != nil {
		return param.Error(c, 400, "", nil)
	}
	if err := service.CreateSchema(c.Request().Context(), req.AppID, service.CreateSchemaInput{
		Name:    req.Name,
		Value:   req.Value,
		Comment: req.Comment,
	}); err != nil {
		return param.ServiceError(c, err)
	}
	return param.Ok(c, nil)
}

func GetSchema(c *echo.Context) error {
	var req param.SchemaPathParams
	if err := c.Bind(&req); err != nil {
		return param.Error(c, 400, "", nil)
	}
	schema, err := service.GetSchema(c.Request().Context(), req.AppID, req.SchemaID)
	if err != nil {
		return param.ServiceError(c, err)
	}
	return param.Ok(c, schema)
}

func UpdateSchema(c *echo.Context) error {
	var req param.UpdateSchemaRequest
	if err := c.Bind(&req); err != nil {
		return param.Error(c, 400, "", nil)
	}
	if err := service.UpdateSchema(c.Request().Context(), req.AppID, req.SchemaID, service.UpdateSchemaInput{
		Name:    req.Name,
		Value:   req.Value,
		Comment: req.Comment,
	}); err != nil {
		return param.ServiceError(c, err)
	}
	return param.Ok(c, nil)
}

func DeleteSchema(c *echo.Context) error {
	var req param.SchemaPathParams
	if err := c.Bind(&req); err != nil {
		return param.Error(c, 400, "", nil)
	}
	if err := service.DeleteSchema(c.Request().Context(), req.AppID, req.SchemaID); err != nil {
		return param.ServiceError(c, err)
	}
	return param.Ok(c, nil)
}

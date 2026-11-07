package controller

import (
	"fmt"

	"github.com/BingyanStudio/config-center-next/internal/controller/param"
	"github.com/BingyanStudio/config-center-next/internal/model"
	uschema "github.com/BingyanStudio/config-center-next/internal/utils/schema"
	"github.com/go-playground/errors/v5"
	"github.com/labstack/echo/v5"
	"gorm.io/gorm"
)

func GetSchemas(c *echo.Context) error {
	var req param.GetSchemasRequest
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

	queryFliter, err := req.ToQueryFilter()
	if err != nil {
		// TODO: detailed information
		return param.Error(c, 400, "", nil)
	}

	schemas, err := model.GetSchemas(c.Request().Context(), app.ID, *queryFliter)
	if err != nil {
		return param.Error(c, 500, "", err)
	}

	return param.Ok(c, schemas)
}

func CreateSchema(c *echo.Context) error {
	var req param.CreateSchemaRequest
	if err := c.Bind(&req); err != nil {
		return param.Error(c, 400, "", nil)
	}
	if err := c.Validate(&req); err != nil {
		return param.Error(c, 400, "", nil)
	}

	if req.Value != "" {
		if err := uschema.IsValidSchema(req.Value); err != nil {
			var e *uschema.SchemaError
			if errors.As(err, &e) {
				msg := fmt.Sprintf("schema is not valid: %s", e.Inner.Error())
				return param.Error(c, 400, msg, nil)
			}
			return param.Error(c, 500, "", err)
		}
	}

	app, err := model.GetApplicationByID(c.Request().Context(), req.AppID)
	if errors.Cause(err) == gorm.ErrRecordNotFound {
		return param.Error(c, 404, "application not exist", nil)
	}
	if err != nil {
		return param.Error(c, 500, "", err)
	}

	_, err = model.GetApplicationSchemaByName(c.Request().Context(), app.ID, req.Name)
	if err == nil {
		return param.Error(c, 409, "schema already exist", nil)
	}
	if errors.Cause(err) != gorm.ErrRecordNotFound {
		return param.Error(c, 500, "", err)
	}

	schema := &model.Schema{
		ApplicationID: app.ID,
		Name:          req.Name,
		Value:         req.Value,
		Comment:       req.Comment,
	}
	err = model.CreateSchema(c.Request().Context(), schema)
	if err != nil {
		return param.Error(c, 500, "", nil)
	}

	model.TouchApplicationUpdatedAt(c.Request().Context(), app.ID)

	return param.Ok(c, nil)
}

func GetSchema(c *echo.Context) error {
	var req param.SchemaPathParams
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

	schema, err := model.GetApplicationSchemaByID(c.Request().Context(), app.ID, req.SchemaID)
	if errors.Cause(err) == gorm.ErrRecordNotFound {
		return param.Error(c, 404, "schema not exist", nil)
	}
	if err != nil {
		return param.Error(c, 500, "", err)
	}

	return param.Ok(c, schema)
}

func UpdateSchema(c *echo.Context) error {
	var req param.UpdateSchemaRequest
	if err := c.Bind(&req); err != nil {
		return param.Error(c, 400, "", nil)
	}
	if err := c.Validate(&req); err != nil {
		return param.Error(c, 400, "", nil)
	}

	if req.Value.Set {
		if err := uschema.IsValidSchema(req.Value.Value); err != nil {
			var e *uschema.SchemaError
			if errors.As(err, &e) {
				msg := fmt.Sprintf("schema is not valid: %s", e.Inner.Error())
				return param.Error(c, 400, msg, nil)
			}
			return param.Error(c, 500, "", err)
		}
	}

	app, err := model.GetApplicationByID(c.Request().Context(), req.AppID)
	if errors.Cause(err) == gorm.ErrRecordNotFound {
		return param.Error(c, 404, "application not exist", nil)
	}
	if err != nil {
		return param.Error(c, 500, "", err)
	}

	schema, err := model.GetApplicationSchemaByID(c.Request().Context(), app.ID, req.SchemaID)
	if errors.Cause(err) == gorm.ErrRecordNotFound {
		return param.Error(c, 404, "schema not exist", nil)
	}
	if err != nil {
		return param.Error(c, 500, "", err)
	}

	// check rename
	if req.Name.Set && req.Name.Value != schema.Name {
		_, err := model.GetApplicationSchemaByName(c.Request().Context(), app.ID, req.Name.Value)
		if err == nil {
			return param.Error(c, 409, "schema already exist", nil)
		}
		if errors.Cause(err) != gorm.ErrRecordNotFound {
			return param.Error(c, 500, "", err)
		}
	}

	err = model.UpdateSchema(c.Request().Context(), app.ID, schema.ID, param.ToUpdateMap(req))
	if err != nil {
		return param.Error(c, 500, "", err)
	}

	model.TouchApplicationUpdatedAt(c.Request().Context(), app.ID)

	return param.Ok(c, nil)
}

func DeleteSchema(c *echo.Context) error {
	var req param.SchemaPathParams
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

	schema, err := model.GetApplicationSchemaByID(c.Request().Context(), app.ID, req.SchemaID)
	if errors.Cause(err) == gorm.ErrRecordNotFound {
		return param.Error(c, 404, "schema not exist", nil)
	}
	if err != nil {
		return param.Error(c, 500, "", err)
	}

	err = model.DeleteSchema(c.Request().Context(), app.ID, schema.ID)
	if err != nil {
		return param.Error(c, 500, "", err)
	}

	model.TouchApplicationUpdatedAt(c.Request().Context(), app.ID)

	return param.Ok(c, nil)
}

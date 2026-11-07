package controller

import (
	"fmt"

	"github.com/BingyanStudio/config-center-next/internal/controller/param"
	"github.com/BingyanStudio/config-center-next/internal/event"
	"github.com/BingyanStudio/config-center-next/internal/model"
	"github.com/BingyanStudio/config-center-next/internal/utils"
	uschema "github.com/BingyanStudio/config-center-next/internal/utils/schema"
	"github.com/go-playground/errors/v5"
	"github.com/labstack/echo/v5"
	"gorm.io/gorm"
)

func GetConfigs(c *echo.Context) error {
	var req param.GetConfigsRequest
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

	version, err := model.GetApplicationVersionByID(c.Request().Context(), app.ID, req.VersionID)
	if errors.Cause(err) == gorm.ErrRecordNotFound {
		return param.Error(c, 404, "version not exist", nil)
	}
	if err != nil {
		return param.Error(c, 500, "", err)
	}

	queryFliter, err := req.ToQueryFilter()
	if err != nil {
		// TODO: detailed information
		return param.Error(c, 400, "", nil)
	}

	configs, err := model.GetConfigs(c.Request().Context(), version.ID, *queryFliter)
	if err != nil {
		return param.Error(c, 500, "", err)
	}

	resp := []param.GetConfigResponse{}
	for _, config := range configs {
		res, err := param.ToGetConfigResponse(c.Request().Context(), config)
		if err != nil {
			return param.Error(c, 500, "", err)
		}
		resp = append(resp, *res)
	}

	return param.Ok(c, resp)
}

func CreateConfig(c *echo.Context) error {
	var req param.CreateConfigRequest
	if err := c.Bind(&req); err != nil {
		return param.Error(c, 400, "", nil)
	}
	if err := c.Validate(&req); err != nil {
		return param.Error(c, 400, "", nil)
	}
	if !utils.IsValidConfigType(req.Type) {
		return param.Error(c, 400, "config type is not valid", nil)
	}

	app, err := model.GetApplicationByID(c.Request().Context(), req.AppID)
	if errors.Cause(err) == gorm.ErrRecordNotFound {
		return param.Error(c, 404, "application not exist", nil)
	}
	if err != nil {
		return param.Error(c, 500, "", err)
	}

	version, err := model.GetApplicationVersionByID(c.Request().Context(), app.ID, req.VersionID)
	if errors.Cause(err) == gorm.ErrRecordNotFound {
		return param.Error(c, 404, "version not exist", nil)
	}
	if err != nil {
		return param.Error(c, 500, "", err)
	}

	_, err = model.GetVersionConfigByName(c.Request().Context(), version.ID, req.Name)
	if err == nil {
		return param.Error(c, 409, "config already exist", nil)
	}
	if errors.Cause(err) != gorm.ErrRecordNotFound {
		return param.Error(c, 500, "", err)
	}

	config := &model.Config{
		VersionID: version.ID,
		Name:      req.Name,
		Type:      req.Type,
		Value:     req.Value,
		Comment:   req.Comment,
	}

	// validate config using schema
	if req.SchemaID != nil {
		schema, err := model.GetApplicationSchemaByID(c.Request().Context(), app.ID, *req.SchemaID)
		if errors.Cause(err) == gorm.ErrRecordNotFound {
			return param.Error(c, 404, "schema not exist", nil)
		}
		if err != nil {
			return param.Error(c, 500, "", err)
		}

		err = uschema.ValidateConfig(req.Type, req.Value, schema.Value)

		if err != nil {
			var e *uschema.ValidationError
			if errors.As(err, &e) {
				msg := fmt.Sprintf("config is not vaild: %s", e.Inner.Error())
				return param.Error(c, 400, msg, nil)
			}
			return param.Error(c, 500, "", err)
		}

		config.SchemaID = &schema.ID
	}

	err = model.CreateConfig(c.Request().Context(), config)
	if err != nil {
		return param.Error(c, 500, "", err)
	}

	model.TouchVersionUpdatedAt(c.Request().Context(), version.ID)
	model.TouchApplicationUpdatedAt(c.Request().Context(), app.ID)

	go func() {
		if app.CurrentVersionID != nil && version.ID == *app.CurrentVersionID {
			event.Publish(event.ConfigChange{ApplicationName: app.Name, ConfigName: config.Name, Type: config.Type, Value: config.Value})
		}
	}()

	return param.Ok(c, nil)
}

func GetConfig(c *echo.Context) error {
	var req param.ConfigPathParams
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

	version, err := model.GetApplicationVersionByID(c.Request().Context(), app.ID, req.VersionID)
	if errors.Cause(err) == gorm.ErrRecordNotFound {
		return param.Error(c, 404, "version not exist", nil)
	}
	if err != nil {
		return param.Error(c, 500, "", err)
	}

	config, err := model.GetVersionConfigByID(c.Request().Context(), version.ID, req.ConfigID)
	if errors.Cause(err) == gorm.ErrRecordNotFound {
		return param.Error(c, 404, "config not exist", nil)
	}
	if err != nil {
		return param.Error(c, 500, "", err)
	}

	resp, err := param.ToGetConfigResponse(c.Request().Context(), *config)
	if err != nil {
		return param.Error(c, 500, "", err)
	}

	return param.Ok(c, resp)
}

func UpdateConfig(c *echo.Context) error {
	var req param.UpdateConfigRequest
	if err := c.Bind(&req); err != nil {
		return param.Error(c, 400, "", nil)
	}
	if err := c.Validate(&req); err != nil {
		return param.Error(c, 400, "", nil)
	}
	if req.Type.Set && !utils.IsValidConfigType(req.Type.Value) {
		return param.Error(c, 400, "config type is not valid", nil)
	}

	app, err := model.GetApplicationByID(c.Request().Context(), req.AppID)
	if errors.Cause(err) == gorm.ErrRecordNotFound {
		return param.Error(c, 404, "application not exist", nil)
	}
	if err != nil {
		return param.Error(c, 500, "", err)
	}

	version, err := model.GetApplicationVersionByID(c.Request().Context(), app.ID, req.VersionID)
	if errors.Cause(err) == gorm.ErrRecordNotFound {
		return param.Error(c, 404, "version not exist", nil)
	}
	if err != nil {
		return param.Error(c, 500, "", err)
	}

	config, err := model.GetVersionConfigByID(c.Request().Context(), version.ID, req.ConfigID)
	if errors.Cause(err) == gorm.ErrRecordNotFound {
		return param.Error(c, 404, "config not exist", nil)
	}
	if err != nil {
		return param.Error(c, 500, "", err)
	}

	// check rename
	if req.Name.Set && req.Name.Value != config.Name {
		_, err := model.GetVersionConfigByName(c.Request().Context(), version.ID, req.Name.Value)
		if err == nil {
			return param.Error(c, 409, "config already exist", nil)
		}
		if errors.Cause(err) != gorm.ErrRecordNotFound {
			return param.Error(c, 500, "", err)
		}
	}

	// validate config using schema
	needValidate := false

	configType := config.Type
	if req.Type.Set {
		configType = req.Type.Value
	}

	configValue := config.Value
	if req.Value.Set {
		configValue = req.Value.Value
	}

	schemaValue := ""
	if req.SchemaID.Set {
		if req.SchemaID.Value != nil {
			schema, err := model.GetApplicationSchemaByID(c.Request().Context(), app.ID, *req.SchemaID.Value)
			if errors.Cause(err) == gorm.ErrRecordNotFound {
				return param.Error(c, 404, "schema not exist", nil)
			}
			if err != nil {
				return param.Error(c, 500, "", err)
			}

			schemaValue = schema.Value
			needValidate = true
		}
	} else if config.SchemaID != nil {
		schema, err := model.GetSchemaById(c.Request().Context(), *config.SchemaID)
		if err != nil {
			return param.Error(c, 500, "", err)
		}
		schemaValue = schema.Value
		needValidate = true
	}

	if needValidate {
		err = uschema.ValidateConfig(configType, configValue, schemaValue)

		if err != nil {
			var e *uschema.ValidationError
			if errors.As(err, &e) {
				msg := fmt.Sprintf("config is not vaild: %s", e.Inner.Error())
				return param.Error(c, 400, msg, nil)
			}
			return param.Error(c, 500, "", err)
		}
	}

	err = model.UpdateConfig(c.Request().Context(), version.ID, config.ID, param.ToUpdateMap(req))
	if err != nil {
		return param.Error(c, 500, "", err)
	}

	model.TouchVersionUpdatedAt(c.Request().Context(), version.ID)
	model.TouchApplicationUpdatedAt(c.Request().Context(), app.ID)

	go func() {
		if app.CurrentVersionID != nil && version.ID == *app.CurrentVersionID {
			oldName := config.Name
			newName, newType, newValue := oldName, config.Type, config.Value
			if req.Name.Set {
				newName = req.Name.Value
			}
			if req.Type.Set {
				newType = req.Type.Value
			}
			if req.Value.Set {
				newValue = req.Value.Value
			}
			if oldName != newName {
				event.Publish(event.ConfigChange{ApplicationName: app.Name, ConfigName: oldName, Deleted: true})
			}
			event.Publish(event.ConfigChange{ApplicationName: app.Name, ConfigName: newName, Type: newType, Value: newValue})
		}
	}()

	return param.Ok(c, nil)
}

func DeleteConfig(c *echo.Context) error {
	var req param.ConfigPathParams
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

	version, err := model.GetApplicationVersionByID(c.Request().Context(), app.ID, req.VersionID)
	if errors.Cause(err) == gorm.ErrRecordNotFound {
		return param.Error(c, 404, "version not exist", nil)
	}
	if err != nil {
		return param.Error(c, 500, "", err)
	}

	config, err := model.GetVersionConfigByID(c.Request().Context(), version.ID, req.ConfigID)
	if errors.Cause(err) == gorm.ErrRecordNotFound {
		return param.Error(c, 404, "config not exist", nil)
	}
	if err != nil {
		return param.Error(c, 500, "", err)
	}

	err = model.DeleteConfig(c.Request().Context(), version.ID, config.ID)
	if err != nil {
		return param.Error(c, 500, "", err)
	}

	model.TouchVersionUpdatedAt(c.Request().Context(), version.ID)
	model.TouchApplicationUpdatedAt(c.Request().Context(), app.ID)

	go func() {
		if app.CurrentVersionID != nil && version.ID == *app.CurrentVersionID {
			event.Publish(event.ConfigChange{ApplicationName: app.Name, ConfigName: config.Name, Deleted: true})
		}
	}()

	return param.Ok(c, nil)
}

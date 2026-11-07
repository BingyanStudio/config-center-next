package controller

import (
	"github.com/BingyanStudio/config-center-next/internal/controller/param"
	"github.com/BingyanStudio/config-center-next/internal/model"
	"github.com/go-playground/errors/v5"
	"github.com/labstack/echo/v5"
	"gorm.io/gorm"
)

func GetVersions(c *echo.Context) error {
	var req param.GetVersionsRequest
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

	versions, err := model.GetVersions(c.Request().Context(), app.ID, *queryFliter)
	if err != nil {
		return param.Error(c, 500, "", err)
	}

	return param.Ok(c, versions)
}

func CreateVersion(c *echo.Context) error {
	var req param.CreateVersionRequest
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

	_, err = model.GetApplicationVersionByName(c.Request().Context(), app.ID, req.Name)
	if err == nil {
		return param.Error(c, 409, "version already exist", nil)
	}
	if errors.Cause(err) != gorm.ErrRecordNotFound {
		return param.Error(c, 500, "", err)
	}

	version := &model.Version{
		ApplicationID: app.ID,
		Name:          req.Name,
		Comment:       req.Comment,
	}
	if req.FromVersionID == nil {
		err = model.CreateVersion(c.Request().Context(), version)
		if err != nil {
			return param.Error(c, 500, "", err)
		}
	} else {
		oldVersion, err := model.GetApplicationVersionByID(c.Request().Context(), app.ID, *req.FromVersionID)
		if errors.Cause(err) == gorm.ErrRecordNotFound {
			return param.Error(c, 404, "old version not exist", nil)
		}
		if err != nil {
			return param.Error(c, 500, "", err)
		}

		err = model.CreateVersionFromOld(c.Request().Context(), version, oldVersion)
		if err != nil {
			return param.Error(c, 500, "", err)
		}
	}

	model.TouchApplicationUpdatedAt(c.Request().Context(), app.ID)

	return param.Ok(c, nil)
}

func GetVersion(c *echo.Context) error {
	var req param.VersionPathParams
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

	return param.Ok(c, version)
}

func UpdateVersion(c *echo.Context) error {
	var req param.UpdateVersionRequest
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

	// check rename
	if req.Name.Set && req.Name.Value != version.Name {
		_, err := model.GetApplicationVersionByName(c.Request().Context(), app.ID, req.Name.Value)
		if err == nil {
			return param.Error(c, 409, "version already exist", nil)
		}
		if errors.Cause(err) != gorm.ErrRecordNotFound {
			return param.Error(c, 500, "", err)
		}
	}

	err = model.UpdateVersion(c.Request().Context(), app.ID, version.ID, param.ToUpdateMap(req))
	if err != nil {
		return param.Error(c, 500, "", err)
	}

	model.TouchApplicationUpdatedAt(c.Request().Context(), app.ID)

	return param.Ok(c, nil)
}

func DeleteVersion(c *echo.Context) error {
	var req param.VersionPathParams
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

	err = model.DeleteVersion(c.Request().Context(), app.ID, version.ID)
	if err != nil {
		return param.Error(c, 500, "", err)
	}

	model.TouchApplicationUpdatedAt(c.Request().Context(), app.ID)

	return param.Ok(c, nil)
}

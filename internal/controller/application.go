package controller

import (
	"context"
	"time"

	"github.com/BingyanStudio/config-center-next/internal/controller/param"
	"github.com/BingyanStudio/config-center-next/internal/event"
	"github.com/BingyanStudio/config-center-next/internal/model"
	"github.com/BingyanStudio/config-center-next/internal/utils/k8s"
	"github.com/go-playground/errors/v5"
	"github.com/labstack/echo/v5"
	"github.com/sirupsen/logrus"
	"gorm.io/gorm"
)

const eventTimeout = 5 * time.Second

func GetApplications(c *echo.Context) error {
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

func CreateApplication(c *echo.Context) error {
	var req param.CreateApplicationRequest
	if err := c.Bind(&req); err != nil {
		return param.Error(c, 400, "", nil)
	}
	if err := c.Validate(&req); err != nil {
		return param.Error(c, 400, "", nil)
	}

	app := &model.Application{
		Name:          req.Name,
		AllowExternal: req.AllowExternal,
		K8sNamespace:  req.K8sNamespace,
		K8sDeployment: req.K8sDeployment,
		Comment:       req.Comment,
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

func GetApplication(c *echo.Context) error {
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

func UpdateApplication(c *echo.Context) error {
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

	if req.CurrentVersionID.Set {
		_, err := model.GetApplicationVersionByID(c.Request().Context(), app.ID, req.CurrentVersionID.Value)
		if errors.Cause(err) == gorm.ErrRecordNotFound {
			return param.Error(c, 404, "version not exist", nil)
		}
		if err != nil {
			return param.Error(c, 500, "", err)
		}
	}

	err = model.UpdateApplication(c.Request().Context(), app.ID, param.ToUpdateMap(req))
	if errors.Cause(err) == gorm.ErrDuplicatedKey {
		return param.Error(c, 409, "application already exist", nil)
	}
	if err != nil {
		return param.Error(c, 500, "", err)
	}

	ctx, cancel := context.WithTimeout(context.Background(), eventTimeout)
	go func() {
		defer cancel()

		oldName := app.Name
		newName := oldName
		if req.Name.Set {
			newName = req.Name.Value
		}
		renamed := newName != oldName

		oldCurrentID := app.CurrentVersionID
		newCurrentID := oldCurrentID
		if req.CurrentVersionID.Set {
			newCurrentID = &req.CurrentVersionID.Value
		}

		versionSwitched := (oldCurrentID == nil) != (newCurrentID == nil) || (oldCurrentID != nil && newCurrentID != nil && *oldCurrentID != *newCurrentID)

		if !renamed && !versionSwitched {
			return
		}

		var newCfgs []model.Config
		if newCurrentID != nil {
			cfgs, err := model.GetConfigs(ctx, *newCurrentID, model.QueryFilter{Limit: -1})
			if err != nil {
				logrus.Errorf("notify: failed to get new configs (app=%q): %v", newName, err)
				return
			}
			newCfgs = cfgs
		}

		newNames := map[string]struct{}{}
		for _, cfg := range newCfgs {
			newNames[cfg.Name] = struct{}{}
		}
		var oldNames []string
		if oldCurrentID != nil {
			names, err := model.GetConfigNames(ctx, *oldCurrentID)
			if err != nil {
				logrus.Errorf("notify: failed to get old config names (app=%q): %v", oldName, err)
				return
			}
			oldNames = names
		}

		for _, name := range oldNames {
			_, inNew := newNames[name]
			if renamed || !inNew {
				event.Publish(event.ConfigChange{ApplicationName: oldName, ConfigName: name, Deleted: true})
			}
		}

		for _, cfg := range newCfgs {
			event.Publish(event.ConfigChange{ApplicationName: newName, ConfigName: cfg.Name, Type: cfg.Type, Value: cfg.Value})
		}
	}()

	return param.Ok(c, nil)
}

func DeleteApplication(c *echo.Context) error {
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

	go event.PublishAppDeleted(app.Name)

	return param.Ok(c, nil)
}

func RestartApplication(c *echo.Context) error {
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

	if app.K8sNamespace == "" || app.K8sDeployment == "" {
		return param.Error(c, 400, "application is not associated with a k8s deployment", nil)
	}
	err = k8s.RestartDeployment(c.Request().Context(), app.K8sNamespace, app.K8sDeployment)
	if err != nil {
		return param.Error(c, 500, "", err)
	}

	return param.Ok(c, nil)
}

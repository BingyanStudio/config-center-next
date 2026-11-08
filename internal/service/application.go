package service

import (
	"context"
	"errors"
	"time"

	"github.com/BingyanStudio/config-center-next/internal/event"
	"github.com/BingyanStudio/config-center-next/internal/model"
	"github.com/BingyanStudio/config-center-next/internal/utils/k8s"
	"github.com/sirupsen/logrus"
	"gorm.io/gorm"
)

const eventTimeout = 5 * time.Second

func GetApplications(ctx context.Context, in ApplicationListInput) ([]ApplicationInfo, error) {
	query, err := applicationQuery(in)
	if err != nil {
		return nil, err
	}
	apps, err := model.GetApplications(ctx, query)
	if err != nil {
		return nil, err
	}
	infos := make([]ApplicationInfo, 0, len(apps))
	for _, app := range apps {
		info, err := applicationInfo(ctx, app)
		if err != nil {
			return nil, err
		}
		infos = append(infos, info)
	}
	return infos, nil
}

func GetApplication(ctx context.Context, appID uint) (*ApplicationInfo, error) {
	app, err := model.GetApplicationByID(ctx, appID)
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, &Error{Kind: KindNotFound, Message: "application not exist", Cause: err}
	}
	if err != nil {
		return nil, err
	}
	info, err := applicationInfo(ctx, *app)
	if err != nil {
		return nil, err
	}
	return &info, nil
}

func CreateApplication(ctx context.Context, in CreateApplicationInput) error {
	if err := validateInput(in); err != nil {
		return err
	}
	app := &model.Application{
		Name:          in.Name,
		AllowExternal: in.AllowExternal,
		K8sNamespace:  in.K8sNamespace,
		K8sDeployment: in.K8sDeployment,
		Comment:       in.Comment,
	}
	err := model.CreateApplicationWithDefaultVersion(ctx, app, in.DefaultVersionName)
	if errors.Is(err, gorm.ErrDuplicatedKey) {
		return &Error{Kind: KindConflict, Message: "application already exist", Cause: err}
	}
	return err
}

func UpdateApplication(ctx context.Context, appID uint, in UpdateApplicationInput) error {
	if err := validateInput(in); err != nil {
		return err
	}
	app, err := model.GetApplicationByID(ctx, appID)
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return &Error{Kind: KindNotFound, Message: "application not exist", Cause: err}
	}
	if err != nil {
		return err
	}
	if in.CurrentVersionID.Set {
		_, err := model.GetApplicationVersionByID(ctx, app.ID, in.CurrentVersionID.Value)
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return &Error{Kind: KindNotFound, Message: "version not exist", Cause: err}
		}
		if err != nil {
			return err
		}
	}
	updates := map[string]any{}
	if in.Name.Set {
		updates["name"] = in.Name.Value
	}
	if in.CurrentVersionID.Set {
		updates["current_version_id"] = in.CurrentVersionID.Value
	}
	if in.AllowExternal.Set {
		updates["allow_external"] = in.AllowExternal.Value
	}
	if in.K8sNamespace.Set {
		updates["k8s_namespace"] = in.K8sNamespace.Value
	}
	if in.K8sDeployment.Set {
		updates["k8s_deployment"] = in.K8sDeployment.Value
	}
	if in.Comment.Set {
		updates["comment"] = in.Comment.Value
	}
	err = model.UpdateApplication(ctx, app.ID, updates)
	if errors.Is(err, gorm.ErrDuplicatedKey) {
		return &Error{Kind: KindConflict, Message: "application already exist", Cause: err}
	}
	if err != nil {
		return err
	}

	notifyCtx, cancel := context.WithTimeout(context.Background(), eventTimeout)
	go func() {
		defer cancel()
		oldName := app.Name
		newName := oldName
		if in.Name.Set {
			newName = in.Name.Value
		}
		renamed := newName != oldName
		oldCurrentID := app.CurrentVersionID
		newCurrentID := oldCurrentID
		if in.CurrentVersionID.Set {
			newCurrentID = &in.CurrentVersionID.Value
		}
		versionSwitched := (oldCurrentID == nil) != (newCurrentID == nil) || (oldCurrentID != nil && newCurrentID != nil && *oldCurrentID != *newCurrentID)
		if !renamed && !versionSwitched {
			return
		}
		var newCfgs []model.Config
		if newCurrentID != nil {
			cfgs, err := model.GetConfigs(notifyCtx, *newCurrentID, model.QueryFilter{Limit: -1})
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
			names, err := model.GetConfigNames(notifyCtx, *oldCurrentID)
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
	return nil
}

func DeleteApplication(ctx context.Context, appID uint) error {
	app, err := model.GetApplicationByID(ctx, appID)
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return &Error{Kind: KindNotFound, Message: "application not exist", Cause: err}
	}
	if err != nil {
		return err
	}
	if err := model.DeleteApplication(ctx, app.ID); err != nil {
		return err
	}
	go event.PublishAppDeleted(app.Name)
	return nil
}

func RestartApplication(ctx context.Context, appID uint) error {
	app, err := model.GetApplicationByID(ctx, appID)
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return &Error{Kind: KindNotFound, Message: "application not exist", Cause: err}
	}
	if err != nil {
		return err
	}
	return restartApplication(ctx, *app)
}

func RestartApplicationByName(ctx context.Context, appName string) error {
	app, err := model.GetApplicationByName(ctx, appName)
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return &Error{Kind: KindNotFound, Message: "application not exist", Cause: err}
	}
	if err != nil {
		return err
	}
	return restartApplication(ctx, *app)
}

func restartApplication(ctx context.Context, app model.Application) error {
	if app.K8sNamespace == "" || app.K8sDeployment == "" {
		return &Error{Kind: KindInvalidArgument, Message: "application is not associated with a k8s deployment"}
	}
	return k8s.RestartDeployment(ctx, app.K8sNamespace, app.K8sDeployment)
}

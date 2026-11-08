package service

import (
	"context"
	"errors"

	"github.com/BingyanStudio/config-center-next/internal/model"
	"gorm.io/gorm"
)

func currentVersion(ctx context.Context, appName string) (*model.Version, error) {
	app, err := model.GetApplicationByName(ctx, appName)
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, &Error{Kind: KindNotFound, Message: "application not exist"}
	}
	if err != nil {
		return nil, err
	}
	if app.CurrentVersionID == nil {
		return nil, &Error{Kind: KindNotFound, Message: "version not exist"}
	}
	version, err := model.GetVersionByID(ctx, *app.CurrentVersionID)
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, &Error{Kind: KindNotFound, Message: "version not exist"}
	}
	if err != nil {
		return nil, err
	}
	return version, nil
}

func GetCurrentConfigs(ctx context.Context, appName string) ([]ConfigInfo, error) {
	version, err := currentVersion(ctx, appName)
	if err != nil {
		return nil, err
	}
	configs, err := model.GetConfigs(ctx, version.ID, model.QueryFilter{Limit: -1})
	if err != nil {
		return nil, err
	}
	result := make([]ConfigInfo, 0, len(configs))
	for _, cfg := range configs {
		info, err := configInfo(ctx, cfg)
		if err != nil {
			return nil, err
		}
		result = append(result, info)
	}
	return result, nil
}

func GetCurrentConfig(ctx context.Context, appName, configName string) (*model.Config, error) {
	version, err := currentVersion(ctx, appName)
	if err != nil {
		return nil, err
	}
	cfg, err := model.GetVersionConfigByName(ctx, version.ID, configName)
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, &Error{Kind: KindNotFound, Message: "config not exist"}
	}
	if err != nil {
		return nil, err
	}
	return cfg, nil
}

func GetCurrentConfigInfo(ctx context.Context, appName, configName string) (*ConfigInfo, error) {
	cfg, err := GetCurrentConfig(ctx, appName, configName)
	if err != nil {
		return nil, err
	}
	info, err := configInfo(ctx, *cfg)
	if err != nil {
		return nil, err
	}
	return &info, nil
}

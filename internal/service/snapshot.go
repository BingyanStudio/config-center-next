package service

import (
	"context"
	"errors"

	"github.com/BingyanStudio/config-center-next/internal/event"
)

func GetConfigSnapshot(ctx context.Context, appName, configName string) (event.ConfigChange, error) {
	config, err := GetCurrentConfig(ctx, appName, configName)
	if err != nil {
		var businessError *Error
		if errors.As(err, &businessError) && businessError.Kind == KindNotFound {
			return event.ConfigChange{ApplicationName: appName, ConfigName: configName, Deleted: true}, nil
		}
		return event.ConfigChange{}, err
	}
	return event.ConfigChange{
		ApplicationName: appName,
		ConfigName:      config.Name,
		Type:            config.Type,
		Value:           config.Value,
	}, nil
}

package service

import (
	"context"
	"errors"

	"github.com/BingyanStudio/config-center-next/internal/event"
	"github.com/BingyanStudio/config-center-next/internal/model"
	"github.com/BingyanStudio/config-center-next/internal/utils"
	uschema "github.com/BingyanStudio/config-center-next/internal/utils/schema"
	"gorm.io/gorm"
)

func configApplicationVersion(ctx context.Context, appID, versionID uint) (*model.Application, *model.Version, error) {
	app, err := model.GetApplicationByID(ctx, appID)
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, nil, &Error{Kind: KindNotFound, Message: "application not exist"}
	}
	if err != nil {
		return nil, nil, err
	}
	version, err := model.GetApplicationVersionByID(ctx, app.ID, versionID)
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, nil, &Error{Kind: KindNotFound, Message: "version not exist"}
	}
	if err != nil {
		return nil, nil, err
	}
	return app, version, nil
}

func GetConfigs(ctx context.Context, appID, versionID uint, in ConfigListInput) ([]ConfigInfo, error) {
	_, version, err := configApplicationVersion(ctx, appID, versionID)
	if err != nil {
		return nil, err
	}
	query, err := configQuery(in)
	if err != nil {
		return nil, err
	}
	configs, err := model.GetConfigs(ctx, version.ID, query)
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

func GetConfig(ctx context.Context, appID, versionID, configID uint) (*ConfigInfo, error) {
	_, version, err := configApplicationVersion(ctx, appID, versionID)
	if err != nil {
		return nil, err
	}
	cfg, err := model.GetVersionConfigByID(ctx, version.ID, configID)
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, &Error{Kind: KindNotFound, Message: "config not exist"}
	}
	if err != nil {
		return nil, err
	}
	info, err := configInfo(ctx, *cfg)
	if err != nil {
		return nil, err
	}
	return &info, nil
}

func validateConfigValue(configType, value, schemaValue string) error {
	err := uschema.ValidateConfig(configType, value, schemaValue)
	if err != nil {
		var validation *uschema.ValidationError
		if errors.As(err, &validation) {
			return &Error{Kind: KindInvalidArgument, Message: "config is not vaild: " + validation.Inner.Error(), Cause: err}
		}
	}
	return err
}

func CreateConfig(ctx context.Context, appID, versionID uint, in CreateConfigInput) error {
	if err := validateInput(in); err != nil {
		return err
	}
	if !utils.IsValidConfigType(in.Type) {
		return &Error{Kind: KindInvalidArgument, Message: "config type is not valid"}
	}
	app, version, err := configApplicationVersion(ctx, appID, versionID)
	if err != nil {
		return err
	}
	_, err = model.GetVersionConfigByName(ctx, version.ID, in.Name)
	if err == nil {
		return &Error{Kind: KindConflict, Message: "config already exist"}
	}
	if !errors.Is(err, gorm.ErrRecordNotFound) {
		return err
	}
	cfg := &model.Config{VersionID: version.ID, Name: in.Name, Type: in.Type, Value: in.Value, Comment: in.Comment}
	if in.SchemaID != nil {
		schema, err := model.GetApplicationSchemaByID(ctx, app.ID, *in.SchemaID)
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return &Error{Kind: KindNotFound, Message: "schema not exist"}
		}
		if err != nil {
			return err
		}
		if err := validateConfigValue(in.Type, in.Value, schema.Value); err != nil {
			return err
		}
		cfg.SchemaID = &schema.ID
	}
	if err := model.CreateConfig(ctx, cfg); err != nil {
		if errors.Is(err, gorm.ErrDuplicatedKey) {
			return &Error{Kind: KindConflict, Message: "config already exist", Cause: err}
		}
		return err
	}
	model.TouchVersionUpdatedAt(ctx, version.ID)
	model.TouchApplicationUpdatedAt(ctx, app.ID)
	go func() {
		if app.CurrentVersionID != nil && version.ID == *app.CurrentVersionID {
			event.Publish(event.ConfigChange{ApplicationName: app.Name, ConfigName: cfg.Name, Type: cfg.Type, Value: cfg.Value})
		}
	}()
	return nil
}

func UpdateConfig(ctx context.Context, appID, versionID, configID uint, in UpdateConfigInput) error {
	if err := validateInput(in); err != nil {
		return err
	}
	if in.Type.Set && !utils.IsValidConfigType(in.Type.Value) {
		return &Error{Kind: KindInvalidArgument, Message: "config type is not valid"}
	}
	app, version, err := configApplicationVersion(ctx, appID, versionID)
	if err != nil {
		return err
	}
	cfg, err := model.GetVersionConfigByID(ctx, version.ID, configID)
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return &Error{Kind: KindNotFound, Message: "config not exist"}
	}
	if err != nil {
		return err
	}
	if in.Name.Set && in.Name.Value != cfg.Name {
		_, err := model.GetVersionConfigByName(ctx, version.ID, in.Name.Value)
		if err == nil {
			return &Error{Kind: KindConflict, Message: "config already exist"}
		}
		if !errors.Is(err, gorm.ErrRecordNotFound) {
			return err
		}
	}
	configType, configValue := cfg.Type, cfg.Value
	if in.Type.Set {
		configType = in.Type.Value
	}
	if in.Value.Set {
		configValue = in.Value.Value
	}
	needValidate, schemaValue := false, ""
	if in.SchemaID.Set {
		if in.SchemaID.Value != nil {
			schema, err := model.GetApplicationSchemaByID(ctx, app.ID, *in.SchemaID.Value)
			if errors.Is(err, gorm.ErrRecordNotFound) {
				return &Error{Kind: KindNotFound, Message: "schema not exist"}
			}
			if err != nil {
				return err
			}
			schemaValue, needValidate = schema.Value, true
		}
	} else if cfg.SchemaID != nil {
		schema, err := model.GetSchemaById(ctx, *cfg.SchemaID)
		if err != nil {
			return err
		}
		schemaValue, needValidate = schema.Value, true
	}
	if needValidate {
		if err := validateConfigValue(configType, configValue, schemaValue); err != nil {
			return err
		}
	}
	updates := map[string]any{}
	if in.Name.Set {
		updates["name"] = in.Name.Value
	}
	if in.Value.Set {
		updates["value"] = in.Value.Value
	}
	if in.Type.Set {
		updates["type"] = in.Type.Value
	}
	if in.SchemaID.Set {
		updates["schema_id"] = in.SchemaID.Value
	}
	if in.Comment.Set {
		updates["comment"] = in.Comment.Value
	}
	if err := model.UpdateConfig(ctx, version.ID, cfg.ID, updates); err != nil {
		if errors.Is(err, gorm.ErrDuplicatedKey) {
			return &Error{Kind: KindConflict, Message: "config already exist", Cause: err}
		}
		return err
	}
	model.TouchVersionUpdatedAt(ctx, version.ID)
	model.TouchApplicationUpdatedAt(ctx, app.ID)
	go func() {
		if app.CurrentVersionID != nil && version.ID == *app.CurrentVersionID {
			newName := cfg.Name
			if in.Name.Set {
				newName = in.Name.Value
			}
			if cfg.Name != newName {
				event.Publish(event.ConfigChange{ApplicationName: app.Name, ConfigName: cfg.Name, Deleted: true})
			}
			event.Publish(event.ConfigChange{ApplicationName: app.Name, ConfigName: newName, Type: configType, Value: configValue})
		}
	}()
	return nil
}

func DeleteConfig(ctx context.Context, appID, versionID, configID uint) error {
	app, version, err := configApplicationVersion(ctx, appID, versionID)
	if err != nil {
		return err
	}
	cfg, err := model.GetVersionConfigByID(ctx, version.ID, configID)
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return &Error{Kind: KindNotFound, Message: "config not exist"}
	}
	if err != nil {
		return err
	}
	if err := model.DeleteConfig(ctx, version.ID, cfg.ID); err != nil {
		return err
	}
	model.TouchVersionUpdatedAt(ctx, version.ID)
	model.TouchApplicationUpdatedAt(ctx, app.ID)
	go func() {
		if app.CurrentVersionID != nil && version.ID == *app.CurrentVersionID {
			event.Publish(event.ConfigChange{ApplicationName: app.Name, ConfigName: cfg.Name, Deleted: true})
		}
	}()
	return nil
}

package service

import (
	"context"
	"fmt"

	"github.com/BingyanStudio/config-center-next/internal/model"
)

var applicationSortFields = map[string]bool{"name": true, "allow_external": true, "created_at": true, "updated_at": true}
var configSortFields = map[string]bool{"name": true, "type": true, "created_at": true, "updated_at": true}
var namedSortFields = map[string]bool{"name": true, "created_at": true, "updated_at": true}

func queryFilter(options ListOptions, allowed map[string]bool) (model.QueryFilter, error) {
	filter := model.QueryFilter{Where: map[string]any{}, Offset: options.Offset, Limit: -1}
	if options.Limit != nil {
		filter.Limit = *options.Limit
	}
	if len(options.Sort) > 0 {
		filter.Order = make(map[string]bool, len(options.Sort))
		for _, sort := range options.Sort {
			if !allowed[sort.Field] {
				return model.QueryFilter{}, &Error{Kind: KindInvalidArgument}
			}
			filter.Order[sort.Field] = sort.Desc
		}
	}
	return filter, nil
}

func applicationQuery(in ApplicationListInput) (model.QueryFilter, error) {
	filter, err := queryFilter(in.Options, applicationSortFields)
	if err != nil {
		return model.QueryFilter{}, err
	}
	if in.Name != "" {
		filter.Where["name"] = in.Name
	}
	if in.AllowExternal != nil {
		filter.Where["allow_external"] = *in.AllowExternal
	}
	return filter, nil
}

func configQuery(in ConfigListInput) (model.QueryFilter, error) {
	filter, err := queryFilter(in.Options, configSortFields)
	if err != nil {
		return model.QueryFilter{}, err
	}
	if in.Name != "" {
		filter.Where["name"] = in.Name
	}
	if in.Type != "" {
		filter.Where["type"] = in.Type
	}
	return filter, nil
}

func versionQuery(in VersionListInput) (model.QueryFilter, error) {
	filter, err := queryFilter(in.Options, namedSortFields)
	if err != nil {
		return model.QueryFilter{}, err
	}
	if in.Name != "" {
		filter.Where["name"] = in.Name
	}
	return filter, nil
}

func schemaQuery(in SchemaListInput) (model.QueryFilter, error) {
	filter, err := queryFilter(in.Options, namedSortFields)
	if err != nil {
		return model.QueryFilter{}, err
	}
	if in.Name != "" {
		filter.Where["name"] = in.Name
	}
	return filter, nil
}

func applicationInfo(ctx context.Context, app model.Application) (ApplicationInfo, error) {
	info := ApplicationInfo{Application: app}
	if app.CurrentVersionID != nil {
		version, err := model.GetVersionByID(ctx, *app.CurrentVersionID)
		if err != nil {
			return ApplicationInfo{}, fmt.Errorf("failed to make get application response: %w", err)
		}
		info.CurrentVersionName = &version.Name
	}
	return info, nil
}

func configInfo(ctx context.Context, cfg model.Config) (ConfigInfo, error) {
	info := ConfigInfo{Config: cfg}
	if cfg.SchemaID != nil {
		schema, err := model.GetSchemaById(ctx, *cfg.SchemaID)
		if err != nil {
			return ConfigInfo{}, fmt.Errorf("failed to make get config response: %w", err)
		}
		info.SchemaName = &schema.Name
	}
	return info, nil
}

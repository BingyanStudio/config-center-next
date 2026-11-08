package service

import (
	"context"
	"errors"

	"github.com/BingyanStudio/config-center-next/internal/model"
	uschema "github.com/BingyanStudio/config-center-next/internal/utils/schema"
	"gorm.io/gorm"
)

func GetSchemas(ctx context.Context, appID uint, in SchemaListInput) ([]model.Schema, error) {
	app, err := model.GetApplicationByID(ctx, appID)
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, &Error{Kind: KindNotFound, Message: "application not exist"}
	}
	if err != nil {
		return nil, err
	}

	filter, err := schemaQuery(in)
	if err != nil {
		return nil, err
	}
	return model.GetSchemas(ctx, app.ID, filter)
}

func GetSchema(ctx context.Context, appID, schemaID uint) (*model.Schema, error) {
	app, err := model.GetApplicationByID(ctx, appID)
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, &Error{Kind: KindNotFound, Message: "application not exist"}
	}
	if err != nil {
		return nil, err
	}

	schema, err := model.GetApplicationSchemaByID(ctx, app.ID, schemaID)
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, &Error{Kind: KindNotFound, Message: "schema not exist"}
	}
	if err != nil {
		return nil, err
	}
	return schema, nil
}

func CreateSchema(ctx context.Context, appID uint, in CreateSchemaInput) error {
	if err := validateInput(in); err != nil {
		return err
	}

	if in.Value != "" {
		if err := uschema.IsValidSchema(in.Value); err != nil {
			var schemaErr *uschema.SchemaError
			if errors.As(err, &schemaErr) {
				return &Error{Kind: KindInvalidArgument, Message: "schema is not valid: " + schemaErr.Inner.Error(), Cause: err}
			}
			return err
		}
	}

	app, err := model.GetApplicationByID(ctx, appID)
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return &Error{Kind: KindNotFound, Message: "application not exist"}
	}
	if err != nil {
		return err
	}

	_, err = model.GetApplicationSchemaByName(ctx, app.ID, in.Name)
	if err == nil {
		return &Error{Kind: KindConflict, Message: "schema already exist"}
	}
	if !errors.Is(err, gorm.ErrRecordNotFound) {
		return err
	}

	schema := &model.Schema{
		ApplicationID: app.ID,
		Name:          in.Name,
		Value:         in.Value,
		Comment:       in.Comment,
	}
	if err := model.CreateSchema(ctx, schema); err != nil {
		if errors.Is(err, gorm.ErrDuplicatedKey) {
			return &Error{Kind: KindConflict, Message: "schema already exist", Cause: err}
		}
		return err
	}

	model.TouchApplicationUpdatedAt(ctx, app.ID)
	return nil
}

func UpdateSchema(ctx context.Context, appID, schemaID uint, in UpdateSchemaInput) error {
	if err := validateInput(in); err != nil {
		return err
	}

	if in.Value.Set {
		if err := uschema.IsValidSchema(in.Value.Value); err != nil {
			var schemaErr *uschema.SchemaError
			if errors.As(err, &schemaErr) {
				return &Error{Kind: KindInvalidArgument, Message: "schema is not valid: " + schemaErr.Inner.Error(), Cause: err}
			}
			return err
		}
	}

	app, err := model.GetApplicationByID(ctx, appID)
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return &Error{Kind: KindNotFound, Message: "application not exist"}
	}
	if err != nil {
		return err
	}

	schema, err := model.GetApplicationSchemaByID(ctx, app.ID, schemaID)
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return &Error{Kind: KindNotFound, Message: "schema not exist"}
	}
	if err != nil {
		return err
	}

	if in.Name.Set && in.Name.Value != schema.Name {
		_, err := model.GetApplicationSchemaByName(ctx, app.ID, in.Name.Value)
		if err == nil {
			return &Error{Kind: KindConflict, Message: "schema already exist"}
		}
		if !errors.Is(err, gorm.ErrRecordNotFound) {
			return err
		}
	}

	updates := make(map[string]any)
	if in.Name.Set {
		updates["name"] = in.Name.Value
	}
	if in.Value.Set {
		updates["value"] = in.Value.Value
	}
	if in.Comment.Set {
		updates["comment"] = in.Comment.Value
	}
	if err := model.UpdateSchema(ctx, app.ID, schema.ID, updates); err != nil {
		if errors.Is(err, gorm.ErrDuplicatedKey) {
			return &Error{Kind: KindConflict, Message: "schema already exist", Cause: err}
		}
		return err
	}

	model.TouchApplicationUpdatedAt(ctx, app.ID)
	return nil
}

func DeleteSchema(ctx context.Context, appID, schemaID uint) error {
	app, err := model.GetApplicationByID(ctx, appID)
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return &Error{Kind: KindNotFound, Message: "application not exist"}
	}
	if err != nil {
		return err
	}

	schema, err := model.GetApplicationSchemaByID(ctx, app.ID, schemaID)
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return &Error{Kind: KindNotFound, Message: "schema not exist"}
	}
	if err != nil {
		return err
	}
	if err := model.DeleteSchema(ctx, app.ID, schema.ID); err != nil {
		return err
	}

	model.TouchApplicationUpdatedAt(ctx, app.ID)
	return nil
}

package model

import (
	"context"
	"time"

	"github.com/go-playground/errors/v5"
	"gorm.io/gorm"
)

type Schema struct {
	ID            uint      `json:"id" gorm:"primarykey"`
	CreatedAt     time.Time `json:"created_at"`
	UpdatedAt     time.Time `json:"updated_at"`
	ApplicationID uint      `json:"-"`
	Name          string    `json:"name"`
	Value         string    `json:"value"`
	Comment       *string   `json:"comment" gorm:"not null;default:''"`
}

func GetSchemas(ctx context.Context, appID uint, fliter QueryFilter) ([]Schema, error) {
	schemas, err := BuildQuery[Schema](db, fliter).Where("application_id = ?", appID).Find(ctx)
	if err != nil {
		return nil, errors.Wrap(err, "failed to get schemas")
	}
	return schemas, nil
}

func GetApplicationSchemaByName(ctx context.Context, appID uint, schemaName string) (*Schema, error) {
	schema, err := gorm.G[Schema](db).Where("application_id = ? AND name = ?", appID, schemaName).First(ctx)
	if err != nil {
		return nil, errors.Wrap(err, "failed to get schema by name")
	}
	return &schema, nil
}

func GetApplicationSchemaByID(ctx context.Context, appID uint, schemaID uint) (*Schema, error) {
	schema, err := gorm.G[Schema](db).Where("application_id = ? AND id = ?", appID, schemaID).First(ctx)
	if err != nil {
		return nil, errors.Wrap(err, "failed to get schema by name")
	}
	return &schema, nil
}

func GetSchemaById(ctx context.Context, id uint) (*Schema, error) {
	schema, err := gorm.G[Schema](db).Where("id = ?", id).First(ctx)
	if err != nil {
		return nil, errors.Wrap(err, "failed to get schema by id")
	}
	return &schema, nil
}

func CreateSchema(ctx context.Context, schema *Schema) error {
	err := gorm.G[Schema](db).Create(ctx, schema)
	if err != nil {
		return errors.Wrap(err, "failed to create schema")
	}
	return nil
}

func UpdateSchema(ctx context.Context, appID uint, schemaID uint, d *Schema) error {
	_, err := gorm.G[Schema](db).Where("application_id = ? AND id = ?", appID, schemaID).Updates(ctx, *d)
	if err != nil {
		return errors.Wrap(err, "failed to update schema")
	}
	return nil
}

func DeleteSchema(ctx context.Context, appID uint, schemaID uint) error {
	_, err := gorm.G[Schema](db).Where("application_id = ? AND id = ?", appID, schemaID).Delete(ctx)
	if err != nil {
		return errors.Wrap(err, "failed to delete schema")
	}
	return nil
}

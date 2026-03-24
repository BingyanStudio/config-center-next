package param

import (
	"context"
	"time"

	"github.com/BingyanStudio/config-center-next/model"
	"github.com/go-playground/errors/v5"
)

type CreateConfigRequest struct {
	VersionPathParams
	Name     string `json:"name" validate:"required"`
	Value    string `json:"value"`
	Type     string `json:"type" validate:"required"`
	SchemaID *uint  `json:"schema_id"`
	Comment  string `json:"comment"`
}

type UpdateConfigRequest struct {
	ConfigPathParams
	Name     string  `json:"name"`
	Value    *string `json:"value"`
	Type     string  `json:"type"`
	SchemaID *uint   `json:"schema_id"`
	Comment  *string `json:"comment"`
}

type GetConfigResponse struct {
	ID         uint      `json:"id"`
	CreatedAt  time.Time `json:"created_at"`
	UpdatedAt  time.Time `json:"updated_at"`
	Name       string    `json:"name"`
	Type       string    `json:"type"`
	SchemaID   *uint     `json:"schema_id"`
	SchemaName *string   `json:"schema_name"`
	Value      string    `json:"value"`
	Comment    string    `json:"comment"`
}

func ToGetConfigResponse(ctx context.Context, config model.Config) (*GetConfigResponse, error) {
	res := &GetConfigResponse{
		ID:        config.ID,
		CreatedAt: config.CreatedAt,
		UpdatedAt: config.UpdatedAt,
		Name:      config.Name,
		Type:      config.Type,
	}

	if config.Value != nil {
		res.Value = *config.Value
	}
	if config.Comment != nil {
		res.Comment = *config.Comment
	}
	if config.SchemaID != nil {
		schema, err := model.GetSchemaById(ctx, *config.SchemaID)
		if err != nil {
			return nil, errors.Wrap(err, "failed to make get config response")
		}
		res.SchemaID = &schema.ID
		res.SchemaName = &schema.Name
	}

	return res, nil
}

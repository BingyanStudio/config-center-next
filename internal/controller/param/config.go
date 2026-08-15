package param

import (
	"context"
	"time"

	"github.com/BingyanStudio/config-center-next/internal/model"
	"github.com/go-playground/errors/v5"
)

type ConfigPathParams struct {
	VersionPathParams
	ConfigID uint `param:"config_id"`
}

type GetConfigsRequest struct {
	VersionPathParams
	Name string `query:"name"`
	Type string `query:"type"`
	OrderParams
	PaginationParams
}

var configOrderAllowFields = map[string]bool{
	"name":       true,
	"type":       true,
	"created_at": true,
	"updated_at": true,
}

func (req GetConfigsRequest) ToQueryFilter() (*model.QueryFilter, error) {
	fliter := model.QueryFilter{
		Where: map[string]any{},
	}

	if req.Name != "" {
		fliter.Where["name"] = req.Name
	}
	if req.Type != "" {
		fliter.Where["type"] = req.Type
	}

	err := ApplyOrderParams(req.OrderParams, &fliter, configOrderAllowFields)
	if err != nil {
		return nil, errors.Wrap(err, "failed to apply order params")
	}

	err = ApplyPaginationParams(req.PaginationParams, &fliter)
	if err != nil {
		return nil, errors.Wrap(err, "failed to apply pagination params")
	}

	return &fliter, nil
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
		Value:     config.Value,
		Comment:   config.Comment,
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

type CreateConfigRequest struct {
	VersionPathParams
	Name     string `json:"name" validate:"required,max=63"`
	Value    string `json:"value"`
	Type     string `json:"type" validate:"required"`
	SchemaID *uint  `json:"schema_id"`
	Comment  string `json:"comment"`
}

type UpdateConfigRequest struct {
	ConfigPathParams
	Name     Option[string] `json:"name" validate:"max=63" column:"name"`
	Value    Option[string] `json:"value" column:"value"`
	Type     Option[string] `json:"type" column:"type"`
	SchemaID Option[*uint]  `json:"schema_id" column:"schema_id"`
	Comment  Option[string] `json:"comment" column:"comment"`
}

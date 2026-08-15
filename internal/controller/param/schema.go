package param

import (
	"github.com/BingyanStudio/config-center-next/internal/model"
	"github.com/go-playground/errors/v5"
)

type SchemaPathParams struct {
	ApplicationPathParams
	SchemaID uint `param:"schema_id"`
}

type GetSchemasRequest struct {
	ApplicationPathParams
	Name string `query:"name"`
	OrderParams
	PaginationParams
}

var schemaOrderAllowFields = map[string]bool{
	"name":       true,
	"created_at": true,
	"updated_at": true,
}

func (req GetSchemasRequest) ToQueryFilter() (*model.QueryFilter, error) {
	fliter := model.QueryFilter{
		Where: map[string]any{},
	}

	if req.Name != "" {
		fliter.Where["name"] = req.Name
	}

	err := ApplyOrderParams(req.OrderParams, &fliter, schemaOrderAllowFields)
	if err != nil {
		return nil, errors.Wrap(err, "failed to apply order params")
	}

	err = ApplyPaginationParams(req.PaginationParams, &fliter)
	if err != nil {
		return nil, errors.Wrap(err, "failed to apply pagination params")
	}

	return &fliter, nil
}

type CreateSchemaRequest struct {
	ApplicationPathParams
	Name    string `json:"name" validate:"required,max=63"`
	Value   string `json:"value" validate:"required"`
	Comment string `json:"comment"`
}

type UpdateSchemaRequest struct {
	SchemaPathParams
	Name    Option[string] `json:"name" validate:"max=63" column:"name"`
	Value   Option[string] `json:"value" column:"value"`
	Comment Option[string] `json:"comment" column:"comment"`
}

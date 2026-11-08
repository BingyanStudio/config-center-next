package param

import (
	"github.com/BingyanStudio/config-center-next/internal/utils"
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

type CreateSchemaRequest struct {
	ApplicationPathParams
	Name    string `json:"name"`
	Value   string `json:"value"`
	Comment string `json:"comment"`
}

type UpdateSchemaRequest struct {
	SchemaPathParams
	Name    utils.Option[string] `json:"name"`
	Value   utils.Option[string] `json:"value"`
	Comment utils.Option[string] `json:"comment"`
}

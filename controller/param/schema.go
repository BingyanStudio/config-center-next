package param

type CreateSchemaRequest struct {
	ApplicationPathParams
	Name    string `json:"name" validate:"required"`
	Value   string `json:"value" validate:"required"`
	Comment string `json:"comment"`
}

type UpdateSchemaRequest struct {
	SchemaPathParams
	Name    string  `json:"name"`
	Value   string  `json:"value"`
	Comment *string `json:"comment"`
}

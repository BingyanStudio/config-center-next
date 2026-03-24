package param

type CreateVersionRequest struct {
	ApplicationPathParams
	Name          string `json:"name" validate:"required"`
	Comment       string `json:"comment"`
	FromVersionID *uint  `json:"from_version_id"`
}

type UpdateVersionRequest struct {
	VersionPathParams
	Name    string  `json:"name"`
	Comment *string `json:"comment"`
}

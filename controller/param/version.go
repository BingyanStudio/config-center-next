package param

type CreateVersionRequest struct {
	Name    string `json:"name" validate:"required"`
	Comment string `json:"comment"`
	From    string `json:"from"`
}

type UpdateVersionRequest struct {
	Name    string  `json:"name"`
	Comment *string `json:"comment"`
}

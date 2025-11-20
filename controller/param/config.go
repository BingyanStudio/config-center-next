package param

type CreateConfigRequest struct {
	Name    string `json:"name" validate:"required"`
	Value   string `json:"value"`
	Comment string `json:"comment"`
}

type UpdateConfigRequest struct {
	Name    string  `json:"name"`
	Value   *string `json:"value"`
	Comment *string `json:"comment"`
}

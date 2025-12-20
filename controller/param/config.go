package param

type CreateConfigRequest struct {
	Name    string `json:"name" validate:"required"`
	Value   string `json:"value"`
	Type    string `json:"type" validate:"required"`
	Comment string `json:"comment"`
}

type UpdateConfigRequest struct {
	Name    string  `json:"name"`
	Value   *string `json:"value"`
	Type    string  `json:"type"`
	Comment *string `json:"comment"`
}

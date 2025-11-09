package param

type CreateApplicationRequest struct {
	Name    string `json:"name" validate:"required"`
	Comment string `json:"comment"`
}

type UpdateApplicationRequest struct {
	Name                 string  `json:"name"`
	CurrentVersionNumber *uint   `json:"current_version_number"`
	Comment              *string `json:"comment"`
}

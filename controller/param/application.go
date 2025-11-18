package param

type CreateApplicationRequest struct {
	Name               string `json:"name" validate:"required"`
	CurrentVersionName string `json:"current_version_name" validate:"required"`
	Comment            string `json:"comment"`
}

type UpdateApplicationRequest struct {
	Name               string  `json:"name"`
	CurrentVersionName *string `json:"current_version_name"`
	Comment            *string `json:"comment"`
}

package param

import (
	"time"
)

type CreateApplicationRequest struct {
	Name               string `json:"name" validate:"required"`
	DefaultVersionName string `json:"default_version_name" validate:"required"`
	Comment            string `json:"comment"`
}

type UpdateApplicationRequest struct {
	Name               string  `json:"name"`
	CurrentVersionName string  `json:"current_version_name"`
	Comment            *string `json:"comment"`
}

type GetApplicationResponse struct {
	CreatedAt          time.Time `json:"created_at"`
	UpdatedAt          time.Time `json:"updated_at"`
	Name               string    `json:"name"`
	CurrentVersionName *string   `json:"current_version_name"`
	Comment            string    `json:"comment"`
}

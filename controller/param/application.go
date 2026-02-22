package param

import (
	"context"
	"time"

	"github.com/BingyanStudio/config-center-next/model"
	"github.com/go-playground/errors/v5"
)

type CreateApplicationRequest struct {
	Name               string `json:"name" validate:"required"`
	DefaultVersionName string `json:"default_version_name" validate:"required"`
	AllowExternal      bool   `json:"allow_external" validate:"required"`
	K8sNamespace       string `json:"k8s_namespace"`
	K8sDeployment      string `json:"k8s_deployment"`
	Comment            string `json:"comment"`
}

type UpdateApplicationRequest struct {
	Name               string  `json:"name"`
	CurrentVersionName string  `json:"current_version_name"`
	AllowExternal      *bool   `json:"allow_external"`
	K8sNamespace       string  `json:"k8s_namespace"`
	K8sDeployment      string  `json:"k8s_deployment"`
	Comment            *string `json:"comment"`
}

type GetApplicationResponse struct {
	CreatedAt          time.Time `json:"created_at"`
	UpdatedAt          time.Time `json:"updated_at"`
	Name               string    `json:"name"`
	CurrentVersionName *string   `json:"current_version_name"`
	AllowExternal      bool      `json:"allow_external"`
	K8sNamespace       string    `json:"k8s_namespace"`
	K8sDeployment      string    `json:"k8s_deployment"`
	Comment            string    `json:"comment"`
}

func ToGetApplicationResponse(ctx context.Context, app *model.Application) (*GetApplicationResponse, error) {
	res := &GetApplicationResponse{
		CreatedAt:     app.CreatedAt,
		UpdatedAt:     app.UpdatedAt,
		Name:          app.Name,
		AllowExternal: app.AllowExternal,
		K8sNamespace:  app.K8sNamespace,
		K8sDeployment: app.K8sDeployment,
	}
	if app.Comment != nil {
		res.Comment = *app.Comment
	} else {
		res.Comment = ""
	}

	if app.CurrentVersionID != nil {
		version, err := model.GetVersionByID(ctx, *app.CurrentVersionID)
		if err != nil {
			return nil, errors.Wrap(err, "failed to make get application response")
		}
		res.CurrentVersionName = &version.Name
	} else {
		res.CurrentVersionName = nil
	}

	return res, nil
}

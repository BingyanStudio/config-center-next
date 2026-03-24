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
	AllowExternal      bool   `json:"allow_external"`
	K8sNamespace       string `json:"k8s_namespace"`
	K8sDeployment      string `json:"k8s_deployment"`
	Comment            string `json:"comment"`
}

type UpdateApplicationRequest struct {
	ApplicationPathParams
	Name             string  `json:"name"`
	CurrentVersionID *uint   `json:"current_version_id"`
	AllowExternal    *bool   `json:"allow_external"`
	K8sNamespace     *string `json:"k8s_namespace"`
	K8sDeployment    *string `json:"k8s_deployment"`
	Comment          *string `json:"comment"`
}

type GetApplicationResponse struct {
	ID                 uint      `json:"id"`
	CreatedAt          time.Time `json:"created_at"`
	UpdatedAt          time.Time `json:"updated_at"`
	Name               string    `json:"name"`
	CurrentVersionID   *uint     `json:"current_version_id"`
	CurrentVersionName *string   `json:"current_version_name"`
	AllowExternal      bool      `json:"allow_external"`
	K8sNamespace       string    `json:"k8s_namespace"`
	K8sDeployment      string    `json:"k8s_deployment"`
	Comment            string    `json:"comment"`
}

func ToGetApplicationResponse(ctx context.Context, app *model.Application) (*GetApplicationResponse, error) {
	res := &GetApplicationResponse{
		ID:            app.ID,
		CreatedAt:     app.CreatedAt,
		UpdatedAt:     app.UpdatedAt,
		Name:          app.Name,
		AllowExternal: *app.AllowExternal,
		K8sNamespace:  *app.K8sNamespace,
		K8sDeployment: *app.K8sDeployment,
		Comment:       *app.Comment,
	}

	if app.CurrentVersionID != nil {
		version, err := model.GetVersionByID(ctx, *app.CurrentVersionID)
		if err != nil {
			return nil, errors.Wrap(err, "failed to make get application response")
		}
		res.CurrentVersionID = &version.ID
		res.CurrentVersionName = &version.Name
	}

	return res, nil
}

package param

import (
	"context"
	"time"

	"github.com/BingyanStudio/config-center-next/model"
	"github.com/go-playground/errors/v5"
)

type ApplicationPathParams struct {
	AppID uint `param:"app_id"`
}

type GetApplicationsRequest struct {
	Name          string       `query:"name"`
	AllowExternal Option[bool] `query:"allow_external"`
	OrderParams
	PaginationParams
}

var appOrderAllowFields = map[string]bool{
	"name":           true,
	"allow_external": true,
	"created_at":     true,
	"updated_at":     true,
}

func (req *GetApplicationsRequest) ToQueryFilter() (*model.QueryFilter, error) {
	fliter := model.QueryFilter{
		Where: map[string]any{},
	}

	if req.Name != "" {
		fliter.Where["name"] = req.Name
	}
	if req.AllowExternal.Set {
		fliter.Where["allow_external"] = req.AllowExternal.Value
	}

	err := ApplyOrderParams(req.OrderParams, &fliter, appOrderAllowFields)
	if err != nil {
		return nil, errors.Wrap(err, "failed to apply order params")
	}

	err = ApplyPaginationParams(req.PaginationParams, &fliter)
	if err != nil {
		return nil, errors.Wrap(err, "failed to apply pagination params")
	}

	return &fliter, nil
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
		AllowExternal: app.AllowExternal,
		K8sNamespace:  app.K8sNamespace,
		K8sDeployment: app.K8sDeployment,
		Comment:       app.Comment,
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

type CreateApplicationRequest struct {
	Name               string `json:"name" validate:"required,max=63"`
	DefaultVersionName string `json:"default_version_name" validate:"required,max=63"`
	AllowExternal      bool   `json:"allow_external"`
	K8sNamespace       string `json:"k8s_namespace" validate:"max=63"`
	K8sDeployment      string `json:"k8s_deployment" validate:"max=63"`
	Comment            string `json:"comment"`
}

type UpdateApplicationRequest struct {
	ApplicationPathParams
	Name             Option[string] `json:"name" validate:"max=63" column:"name"`
	CurrentVersionID Option[uint]   `json:"current_version_id" column:"current_version_id"`
	AllowExternal    Option[bool]   `json:"allow_external" column:"allow_external"`
	K8sNamespace     Option[string] `json:"k8s_namespace" validate:"max=63" column:"k8s_namespace"`
	K8sDeployment    Option[string] `json:"k8s_deployment" validate:"max=63" column:"k8s_deployment"`
	Comment          Option[string] `json:"comment" column:"comment"`
}

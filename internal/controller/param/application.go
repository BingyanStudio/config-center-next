package param

import (
	"time"

	"github.com/BingyanStudio/config-center-next/internal/service"
	"github.com/BingyanStudio/config-center-next/internal/utils"
)

type ApplicationPathParams struct {
	AppID uint `param:"app_id"`
}

type GetApplicationsRequest struct {
	Name          string `query:"name"`
	AllowExternal *bool  `query:"allow_external"`
	OrderParams
	PaginationParams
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

func ToGetApplicationResponse(info service.ApplicationInfo) *GetApplicationResponse {
	app := info.Application
	return &GetApplicationResponse{
		ID:                 app.ID,
		CreatedAt:          app.CreatedAt,
		UpdatedAt:          app.UpdatedAt,
		Name:               app.Name,
		CurrentVersionID:   app.CurrentVersionID,
		CurrentVersionName: info.CurrentVersionName,
		AllowExternal:      app.AllowExternal,
		K8sNamespace:       app.K8sNamespace,
		K8sDeployment:      app.K8sDeployment,
		Comment:            app.Comment,
	}
}

type CreateApplicationRequest struct {
	Name               string `json:"name"`
	DefaultVersionName string `json:"default_version_name"`
	AllowExternal      bool   `json:"allow_external"`
	K8sNamespace       string `json:"k8s_namespace"`
	K8sDeployment      string `json:"k8s_deployment"`
	Comment            string `json:"comment"`
}

type UpdateApplicationRequest struct {
	ApplicationPathParams
	Name             utils.Option[string] `json:"name"`
	CurrentVersionID utils.Option[uint]   `json:"current_version_id"`
	AllowExternal    utils.Option[bool]   `json:"allow_external"`
	K8sNamespace     utils.Option[string] `json:"k8s_namespace"`
	K8sDeployment    utils.Option[string] `json:"k8s_deployment"`
	Comment          utils.Option[string] `json:"comment"`
}

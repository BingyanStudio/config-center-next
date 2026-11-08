package param

import (
	"time"

	"github.com/BingyanStudio/config-center-next/internal/service"
	"github.com/BingyanStudio/config-center-next/internal/utils"
)

type ConfigPathParams struct {
	VersionPathParams
	ConfigID uint `param:"config_id"`
}

type GetConfigsRequest struct {
	VersionPathParams
	Name string `query:"name"`
	Type string `query:"type"`
	OrderParams
	PaginationParams
}

type GetConfigResponse struct {
	ID         uint      `json:"id"`
	CreatedAt  time.Time `json:"created_at"`
	UpdatedAt  time.Time `json:"updated_at"`
	Name       string    `json:"name"`
	Type       string    `json:"type"`
	SchemaID   *uint     `json:"schema_id"`
	SchemaName *string   `json:"schema_name"`
	Value      string    `json:"value"`
	Comment    string    `json:"comment"`
}

func ToGetConfigResponse(info service.ConfigInfo) *GetConfigResponse {
	config := info.Config
	return &GetConfigResponse{
		ID:         config.ID,
		CreatedAt:  config.CreatedAt,
		UpdatedAt:  config.UpdatedAt,
		Name:       config.Name,
		Type:       config.Type,
		SchemaID:   config.SchemaID,
		SchemaName: info.SchemaName,
		Value:      config.Value,
		Comment:    config.Comment,
	}
}

type CreateConfigRequest struct {
	VersionPathParams
	Name     string `json:"name"`
	Value    string `json:"value"`
	Type     string `json:"type"`
	SchemaID *uint  `json:"schema_id"`
	Comment  string `json:"comment"`
}

type UpdateConfigRequest struct {
	ConfigPathParams
	Name     utils.Option[string] `json:"name"`
	Value    utils.Option[string] `json:"value"`
	Type     utils.Option[string] `json:"type"`
	SchemaID utils.Option[*uint]  `json:"schema_id"`
	Comment  utils.Option[string] `json:"comment"`
}

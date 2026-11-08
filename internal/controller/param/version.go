package param

import (
	"github.com/BingyanStudio/config-center-next/internal/utils"
)

type VersionPathParams struct {
	ApplicationPathParams
	VersionID uint `param:"version_id"`
}

type GetVersionsRequest struct {
	ApplicationPathParams
	Name string `query:"name"`
	OrderParams
	PaginationParams
}

type CreateVersionRequest struct {
	ApplicationPathParams
	Name          string `json:"name"`
	Comment       string `json:"comment"`
	FromVersionID *uint  `json:"from_version_id"`
}

type UpdateVersionRequest struct {
	VersionPathParams
	Name    utils.Option[string] `json:"name"`
	Comment utils.Option[string] `json:"comment"`
}

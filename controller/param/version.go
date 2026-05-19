package param

import (
	"github.com/BingyanStudio/config-center-next/model"
	"github.com/go-playground/errors/v5"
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
	Name          string `json:"name" validate:"required"`
	Comment       string `json:"comment"`
	FromVersionID *uint  `json:"from_version_id"`
}

type UpdateVersionRequest struct {
	VersionPathParams
	Name    string  `json:"name"`
	Comment *string `json:"comment"`
}

var versionOrderAllowFields = map[string]bool{
	"name":       true,
	"created_at": true,
	"updated_at": true,
}

func (req GetVersionsRequest) ToQueryFilter() (*model.QueryFilter, error) {
	fliter := model.QueryFilter{
		Where: map[string]any{},
	}

	if req.Name != "" {
		fliter.Where["name"] = req.Name
	}

	err := ApplyOrderParams(req.OrderParams, &fliter, versionOrderAllowFields)
	if err != nil {
		return nil, errors.Wrap(err, "failed to apply order params")
	}

	err = ApplyPaginationParams(req.PaginationParams, &fliter)
	if err != nil {
		return nil, errors.Wrap(err, "failed to apply pagination params")
	}

	return &fliter, nil
}

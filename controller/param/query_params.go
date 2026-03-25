package param

import (
	"fmt"

	"github.com/BingyanStudio/config-center-next/model"
)

type OrderParams struct {
	Order string `query:"order"`
}

type PaginationParams struct {
	Offset int  `query:"offset"`
	Limit  *int `query:"limit"`
}

func ApplyOrderParams(p OrderParams, fliter *model.QueryFilter, allowFields map[string]bool) error {
	if p.Order != "" {
		fliter.Order = ParseOrderString(p.Order, allowFields)
		if fliter.Order == nil {
			return fmt.Errorf("")
		}
	}
	return nil
}

func ApplyPaginationParams(p PaginationParams, fliter *model.QueryFilter) error {
	fliter.Offset = p.Offset
	if p.Limit != nil {
		fliter.Limit = *p.Limit
	} else {
		fliter.Limit = -1
	}
	return nil
}

package param

import (
	"fmt"
	"strings"

	"github.com/BingyanStudio/config-center-next/model"
	"github.com/labstack/echo/v4"
	"github.com/sirupsen/logrus"
)

type Response struct {
	Code    int    `json:"code"`
	Message string `json:"message"`
	Data    any    `json:"data"`
}

func Ok(c echo.Context, data any) error {
	return c.JSON(200, Response{Code: 200, Message: "ok", Data: data})
}

func Error(c echo.Context, code int, message string, err error) error {
	if err != nil {
		logrus.Error(err)
	}
	return c.JSON(code, Response{Code: code, Message: message})
}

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

func ParseOrderString(s string, allowFields map[string]bool) map[string]bool {
	res := map[string]bool{}
	for field := range strings.SplitSeq(s, ",") {
		if len(field) == 0 {
			return nil
		}
		isDesc := false
		if field[0] == '-' {
			isDesc = true
			field = field[1:]
		}
		if !allowFields[field] {
			return nil
		}
		res[field] = isDesc
	}

	return res
}

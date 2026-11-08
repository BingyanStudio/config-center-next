package param

import (
	"errors"
	"strings"

	"github.com/BingyanStudio/config-center-next/internal/service"
	"github.com/labstack/echo/v5"
	"github.com/sirupsen/logrus"
)

type Response struct {
	Code    int    `json:"code"`
	Message string `json:"message"`
	Data    any    `json:"data"`
}

func Ok(c *echo.Context, data any) error {
	return c.JSON(200, Response{Code: 200, Message: "ok", Data: data})
}

func Error(c *echo.Context, code int, message string, err error) error {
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

func ToListOptions(order OrderParams, page PaginationParams) service.ListOptions {
	options := service.ListOptions{Offset: page.Offset, Limit: page.Limit}
	if order.Order != "" {
		for field := range strings.SplitSeq(order.Order, ",") {
			desc := strings.HasPrefix(field, "-")
			options.Sort = append(options.Sort, service.SortField{Field: strings.TrimPrefix(field, "-"), Desc: desc})
		}
	}
	return options
}

func ServiceError(c *echo.Context, err error) error {
	if err == nil {
		return nil
	}
	var businessError *service.Error
	if errors.As(err, &businessError) {
		var code int
		switch businessError.Kind {
		case service.KindInvalidArgument:
			code = 400
		case service.KindNotFound:
			code = 404
		case service.KindConflict:
			code = 409
		case service.KindUnauthenticated:
			code = 401
		case service.KindForbidden:
			code = 403
		default:
			return Error(c, 500, "", err)
		}
		return Error(c, code, businessError.Message, nil)
	}
	return Error(c, 500, "", err)
}

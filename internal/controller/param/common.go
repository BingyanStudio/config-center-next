package param

import (
	"encoding/json"
	"fmt"
	"reflect"
	"regexp"
	"strings"

	"github.com/BingyanStudio/config-center-next/internal/model"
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

type Option[T any] struct {
	Set   bool
	Value T
}

func (o *Option[T]) UnmarshalJSON(data []byte) error {
	o.Set = true
	return json.Unmarshal(data, &o.Value)
}

func (o Option[T]) ValidatorValue() any {
	if !o.Set {
		var t T
		return t
	}
	return o.Value
}

var optionTypeRe = regexp.MustCompile(`^Option(\[|$)`)

// ignore fields without "column" tag
// handles param.Option[T]
func ToUpdateMap(v any) map[string]any {
	res := map[string]any{}

	val := reflect.ValueOf(v)
	typ := val.Type()
	if val.Kind() == reflect.Pointer {
		val = val.Elem()
	}

	for i := 0; i < typ.NumField(); i++ {
		field := typ.Field(i)
		fieldVal := val.Field(i)
		if field.Anonymous {
			continue
		}

		colName := field.Tag.Get("column")
		if colName == "" {
			continue
		}

		if optionTypeRe.MatchString(fieldVal.Type().Name()) {
			if fieldVal.FieldByName("Set").Bool() {
				res[colName] = fieldVal.FieldByName("Value").Interface()
			}
		} else if !fieldVal.IsZero() {
			res[colName] = fieldVal.Interface()
		}
	}
	return res
}

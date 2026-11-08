package utils

import "encoding/json"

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

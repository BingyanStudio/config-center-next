package utils

import (
	"encoding/json"
	"fmt"
	"net"

	"github.com/go-playground/errors/v5"
	"github.com/pelletier/go-toml/v2"
	"github.com/xeipuuv/gojsonschema"
	"go.yaml.in/yaml/v4"
)

func IsValidConfigType(t string) bool {
	switch t {
	case "str", "json", "yaml", "toml":
		return true
	default:
		return false
	}
}

func IsValidSchema(s string) bool {
	_, err := gojsonschema.NewSchema(gojsonschema.NewStringLoader(s))
	return err == nil
}

func IsInternalIP(ip string) bool {
	parsed := net.ParseIP(ip)
	if parsed == nil {
		return false
	}
	return parsed.IsPrivate() || parsed.IsLoopback() || parsed.IsLinkLocalUnicast()
}

func ValidateConfig(config_type string, config_value string, config_schema string) (bool, *gojsonschema.Result, error) {
	if config_type == "str" {
		return true, nil, nil
	}

	schema, err := gojsonschema.NewSchema(gojsonschema.NewStringLoader(config_schema))
	if err != nil {
		return false, nil, errors.Wrap(err, "failed to load schema")
	}

	var m map[string]any
	switch config_type {
	case "json":
		err := json.Unmarshal([]byte(config_value), &m)
		if err != nil {
			return false, nil, errors.Wrap(err, "failed to unmarshal json config")
		}
	case "yaml":
		err := yaml.Unmarshal([]byte(config_value), &m)
		if err != nil {
			return false, nil, errors.Wrap(err, "failed to unmarshal yaml config")
		}
	case "toml":
		err := toml.Unmarshal([]byte(config_value), &m)
		if err != nil {
			return false, nil, errors.Wrap(err, "failed to umarshal toml config")
		}
	default:
		return false, nil, fmt.Errorf("unknown config type")
	}

	res, err := schema.Validate(gojsonschema.NewGoLoader(m))
	if err != nil {
		return false, nil, errors.Wrap(err, "failed to validate config using schema")
	}

	return res.Valid(), res, nil
}

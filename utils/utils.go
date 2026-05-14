package utils

import (
	"encoding/json"
	"fmt"
	"net"
	"strings"

	"github.com/go-playground/errors/v5"
	"github.com/pelletier/go-toml/v2"
	"github.com/santhosh-tekuri/jsonschema/v6"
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

func IsInternalIP(ip string) bool {
	parsed := net.ParseIP(ip)
	if parsed == nil {
		return false
	}
	return parsed.IsPrivate() || parsed.IsLoopback() || parsed.IsLinkLocalUnicast()
}

func IsValidSchema(s string) bool {
	schemaDoc, err := jsonschema.UnmarshalJSON(strings.NewReader(s))
	if err != nil {
		return false
	}

	c := jsonschema.NewCompiler()
	if err := c.AddResource("schema.json", schemaDoc); err != nil {
		return false
	}

	_, err = c.Compile("schema.json")
	return err == nil
}

func ValidateConfig(configType string, configValue string, configSchema string) (bool, error) {
	if configType == "str" {
		return true, nil
	}

	schemaDoc, err := jsonschema.UnmarshalJSON(strings.NewReader(configSchema))
	if err != nil {
		return false, errors.Wrap(err, "failed to unmarshal schema")
	}

	c := jsonschema.NewCompiler()
	err = c.AddResource("schema.json", schemaDoc)
	if err != nil {
		return false, errors.Wrap(err, "failed to add schema resource")
	}
	schema, err := c.Compile("schema.json")
	if err != nil {
		return false, errors.Wrap(err, "failed to compile schema")
	}

	var m map[string]any
	switch configType {
	case "json":
		err := json.Unmarshal([]byte(configValue), &m)
		if err != nil {
			return false, errors.Wrap(err, "failed to unmarshal json config")
		}
	case "yaml":
		err := yaml.Unmarshal([]byte(configValue), &m)
		if err != nil {
			return false, errors.Wrap(err, "failed to unmarshal yaml config")
		}
	case "toml":
		err := toml.Unmarshal([]byte(configValue), &m)
		if err != nil {
			return false, errors.Wrap(err, "failed to umarshal toml config")
		}
	default:
		return false, fmt.Errorf("unknown config type")
	}

	err = schema.Validate(m)
	if err != nil {
		return false, errors.Wrap(err, "failed to validate config using schema")
	}

	return true, nil
}

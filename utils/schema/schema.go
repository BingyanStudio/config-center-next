package schema

import (
	"encoding/json"
	"fmt"
	"strings"

	"github.com/go-playground/errors/v5"
	"github.com/pelletier/go-toml/v2"
	"github.com/santhosh-tekuri/jsonschema/v6"
	"go.yaml.in/yaml/v2"
)

type SchemaError struct {
	Inner error
}

func (e *SchemaError) Error() string {
	return e.Inner.Error()
}

func IsValidSchema(s string) error {
	schemaDoc, err := jsonschema.UnmarshalJSON(strings.NewReader(s))
	if err != nil {
		return &SchemaError{errors.Wrap(err, "failed to unmarshal schema")}
	}

	c := jsonschema.NewCompiler()
	if err := c.AddResource("schema.json", schemaDoc); err != nil {
		return errors.Wrap(err, "failed to add schema to compiler (should not happen)")
	}

	_, err = c.Compile("schema.json")
	if err != nil {
		var e *jsonschema.SchemaValidationError
		if errors.As(err, &e) {
			return &SchemaError{errors.Wrap(err, "failed to compile schema")}
		}
		return errors.Wrap(err, "failed to compile schema")
	}

	return nil
}

type ValidationError struct {
	Inner error
}

func (e *ValidationError) Error() string {
	return e.Inner.Error()
}

func ValidateConfig(configType string, configValue string, configSchema string) error {
	if configType == "str" {
		return nil
	}

	schemaDoc, err := jsonschema.UnmarshalJSON(strings.NewReader(configSchema))
	if err != nil {
		return &SchemaError{errors.Wrap(err, "failed to unmarshal schema")}
	}

	c := jsonschema.NewCompiler()
	if err := c.AddResource("schema.json", schemaDoc); err != nil {
		return errors.Wrap(err, "failed to add schema to compiler (should not happen)")
	}

	schema, err := c.Compile("schema.json")
	if err != nil {
		var e *jsonschema.SchemaValidationError
		if errors.As(err, &e) {
			return &SchemaError{errors.Wrap(err, "failed to compile schema")}
		}
		return errors.Wrap(err, "failed to compile schema")
	}

	var m map[string]any
	switch configType {
	case "json":
		err := json.Unmarshal([]byte(configValue), &m)
		if err != nil {
			return &ValidationError{errors.Wrap(err, "failed to unmarshal json config")}
		}
	case "yaml":
		err := yaml.Unmarshal([]byte(configValue), &m)
		if err != nil {
			return &ValidationError{errors.Wrap(err, "failed to unmarshal yaml config")}
		}
	case "toml":
		err := toml.Unmarshal([]byte(configValue), &m)
		if err != nil {
			return &ValidationError{errors.Wrap(err, "failed to umarshal toml config")}
		}
	default:
		return &ValidationError{fmt.Errorf("unknown config type")}
	}

	err = schema.Validate(m)
	if err != nil {
		return &ValidationError{errors.Wrap(err, "failed to validate config using schema")}
	}

	return nil
}

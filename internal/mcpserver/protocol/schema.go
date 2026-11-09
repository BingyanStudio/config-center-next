package protocol

import mcpsdk "github.com/modelcontextprotocol/go-sdk/mcp"

// Tool defines the wire contract independently of backend initialization and of
// schema inference, which cannot represent utils.Option's PATCH semantics.
func Tool(name string) *mcpsdk.Tool {
	properties := map[string]any{}
	required := []string{}
	description := ""
	readOnly, destructive, openWorld := false, true, false

	addScope := func(ids ...string) {
		for _, id := range ids {
			var label string
			switch id {
			case "app_id":
				label = "Application ID that scopes the operation."
			case "version_id":
				label = "Version ID belonging to the specified application."
			case "schema_id":
				label = "Schema ID belonging to the specified application."
			case "config_id":
				label = "Configuration ID belonging to the specified application and version."
			}
			properties[id] = idProperty(label, false)
			required = append(required, id)
		}
	}
	addPagination := func(fields string) {
		properties["order"] = property("string", "Ordering fields: "+fields+". Prefix a field with '-' for descending order; comma-separated fields use the existing admin ordering rules. Omitted or null means no explicit ordering.", true)
		properties["offset"] = property("integer", "Number of rows to skip; omitted or null is zero.", true)
		properties["limit"] = property("integer", "Maximum rows to return. Omitted or null is unlimited; zero returns no rows; negative values retain existing backend behavior.", true)
	}
	addNameFilter := func() {
		properties["name"] = property("string", "Exact name filter; omitted, null or empty string does not filter by name.", true)
	}
	addComment := func(patch bool) {
		text := "Comment; omitted or null is an empty string."
		if patch {
			text = "Replacement comment. Omit to preserve; empty string or null explicitly clears it."
		}
		properties["comment"] = property("string", text, true)
	}
	addPatchName := func() {
		properties["name"] = property("string", "Replacement name. Omit to preserve; empty string or null explicitly attempts an empty name, subject to existing validation.", true)
	}

	switch name {
	case "list_applications":
		description = "List applications using exact filters and existing admin ordering/pagination."
		readOnly, destructive = true, false
		addNameFilter()
		properties["allow_external"] = property("boolean", "Exact external-access filter, including false; omitted or null applies no filter.", true)
		addPagination("name, allow_external, created_at, updated_at")
	case "create_application":
		description = "Create an application and its initial default version."
		destructive = false
		properties["name"] = property("string", "Name of the new application.", false)
		properties["default_version_name"] = property("string", "Name of the initial version, which becomes the application's current version.", false)
		properties["allow_external"] = property("boolean", "Whether external client access is allowed; omitted or null is false.", true)
		properties["k8s_namespace"] = property("string", "Associated Kubernetes namespace; omitted or null is empty.", true)
		properties["k8s_deployment"] = property("string", "Associated Kubernetes Deployment name; omitted or null is empty.", true)
		addComment(false)
		required = append(required, "name", "default_version_name")
	case "get_application":
		description = "Get an application's details, including nullable current version ID and name."
		readOnly, destructive = true, false
		addScope("app_id")
	case "update_application":
		description = "Update an application. Omitted PATCH fields remain unchanged. current_version_id activates a version belonging to this application; null attempts version 0 and returns 'version not exist', rather than clearing the current version."
		addScope("app_id")
		addPatchName()
		properties["current_version_id"] = idProperty("Version ID to activate, belonging to this application. Omit to preserve; null explicitly attempts version 0, not deactivation.", true)
		properties["allow_external"] = property("boolean", "Replacement external-access setting. Omit to preserve; false or null explicitly sets false.", true)
		properties["k8s_namespace"] = property("string", "Replacement Kubernetes namespace. Omit to preserve; empty string or null clears it.", true)
		properties["k8s_deployment"] = property("string", "Replacement Kubernetes Deployment name. Omit to preserve; empty string or null clears it.", true)
		addComment(true)
	case "delete_application":
		description = "Delete the application, cascading to all its versions, configurations and schemas, including its current active configuration. Existing clients are notified of deletion."
		addScope("app_id")
	case "restart_application":
		description = "Really restart the Kubernetes Deployment associated with this application. Requires a configured Kubernetes namespace and Deployment and performs an external cluster operation."
		openWorld = true
		addScope("app_id")
	case "list_versions":
		description = "List versions belonging to an application using exact name filtering and existing admin ordering/pagination."
		readOnly, destructive = true, false
		addScope("app_id")
		addNameFilter()
		addPagination("name, created_at, updated_at")
	case "create_version":
		description = "Create a version without activating it. Omitted or null from_version_id creates an empty version; a supplied ID clones all configurations from that version in the same application, preserving their values and Schema associations."
		destructive = false
		addScope("app_id")
		properties["name"] = property("string", "Name of the new version.", false)
		properties["from_version_id"] = idProperty("Source version in the same application whose complete configuration set is cloned; omitted or null creates an empty version. Does not activate the new version.", true)
		addComment(false)
		required = append(required, "name")
	case "get_version":
		description = "Get a version belonging to the specified application."
		readOnly, destructive = true, false
		addScope("app_id", "version_id")
	case "update_version":
		description = "Update a version's name and comment. Omitted PATCH fields remain unchanged; this does not activate the version."
		addScope("app_id", "version_id")
		addPatchName()
		addComment(true)
	case "delete_version":
		description = "Delete a version and cascade deletion to all its configurations. Deleting the current version clears the application's current version ID and name and notifies existing clients of removed active configurations."
		addScope("app_id", "version_id")
	case "list_schemas":
		description = "List schemas belonging to an application using exact name filtering and existing admin ordering/pagination."
		readOnly, destructive = true, false
		addScope("app_id")
		addNameFilter()
		addPagination("name, created_at, updated_at")
	case "create_schema":
		description = "Create a validation Schema in an application from its original string contents. Existing service validation applies."
		destructive = false
		addScope("app_id")
		properties["name"] = property("string", "Name of the new Schema.", false)
		properties["value"] = property("string", "Complete original Schema document as a string, not an MCP JSON object; contents are not reformatted.", false)
		addComment(false)
		required = append(required, "name", "value")
	case "get_schema":
		description = "Get a Schema, including its complete original document string, belonging to the specified application."
		readOnly, destructive = true, false
		addScope("app_id", "schema_id")
	case "update_schema":
		description = "Update a Schema. Omitted PATCH fields remain unchanged; Schema content remains an original string and is validated by the existing service."
		addScope("app_id", "schema_id")
		addPatchName()
		properties["value"] = property("string", "Complete replacement Schema document string, not an MCP JSON object. Omit to preserve; empty string or null attempts an empty document, subject to existing validation.", true)
		addComment(true)
	case "delete_schema":
		description = "Delete a Schema belonging to an application. This does not delete configurations or switch the current version; remove configuration references first to avoid dangling Schema associations."
		addScope("app_id", "schema_id")
	case "list_configs":
		description = "List configurations in an application's version using exact name/type filters and existing admin ordering/pagination. Includes complete configuration values and nullable Schema associations."
		readOnly, destructive = true, false
		addScope("app_id", "version_id")
		addNameFilter()
		properties["type"] = property("string", "Exact configuration type filter; omitted, null or empty string does not filter by type.", true)
		addPagination("name, type, created_at, updated_at")
	case "create_config":
		description = "Create a configuration in an application's version, optionally associating a Schema from the same application. Value is preserved as a string; existing service type and Schema validation applies."
		destructive = false
		addScope("app_id", "version_id")
		properties["name"] = property("string", "Name of the new configuration.", false)
		properties["type"] = property("string", "Configuration format understood by the existing service: str, json, yaml or toml.", false)
		properties["value"] = property("string", "Original configuration contents as a string, never an MCP JSON object; omitted or null is empty.", true)
		properties["schema_id"] = idProperty("Validation Schema ID belonging to this application; omitted or null means no Schema association.", true)
		addComment(false)
		required = append(required, "name", "type")
	case "get_config":
		description = "Get a configuration from an application's version, including its full original value string and nullable Schema ID/name."
		readOnly, destructive = true, false
		addScope("app_id", "version_id", "config_id")
	case "update_config":
		description = "Update a configuration. Omitted PATCH fields remain unchanged; schema_id:null explicitly removes the Schema association, while an ID associates a Schema in the same application. Configuration values remain original strings. Active-version changes notify existing clients."
		addScope("app_id", "version_id", "config_id")
		addPatchName()
		properties["type"] = property("string", "Replacement configuration format (str, json, yaml or toml). Omit to preserve; empty string or null attempts an empty type, subject to existing validation.", true)
		properties["value"] = property("string", "Complete original replacement configuration string, not an MCP JSON object. Omit to preserve; empty string or null explicitly sets an empty string.", true)
		properties["schema_id"] = idProperty("Replacement validation Schema ID in this application. Omit to preserve the association; null removes it; an ID explicitly replaces it.", true)
		addComment(true)
	case "delete_config":
		description = "Delete a configuration from the specified application and version without deleting its Schema or version. If the version is current, existing clients receive a configuration-deletion event."
		addScope("app_id", "version_id", "config_id")
	default:
		panic("unknown admin MCP tool: " + name)
	}

	return &mcpsdk.Tool{
		Name:        name,
		Description: description,
		InputSchema: map[string]any{
			"type":                 "object",
			"properties":           properties,
			"required":             required,
			"additionalProperties": false,
		},
		OutputSchema: map[string]any{
			"type": "object",
			"properties": map[string]any{
				"code":    property("integer", "Existing admin response status code.", false),
				"message": property("string", "Success message or existing public service error message; internal errors have an empty message.", false),
				"data":    map[string]any{},
			},
			"required":             []string{"code", "message", "data"},
			"additionalProperties": false,
		},
		Annotations: &mcpsdk.ToolAnnotations{
			ReadOnlyHint:    readOnly,
			DestructiveHint: &destructive,
			IdempotentHint:  false,
			OpenWorldHint:   &openWorld,
		},
	}
}

func property(kind, description string, nullable bool) map[string]any {
	p := map[string]any{"type": kind, "description": description}
	if nullable {
		p["type"] = []string{kind, "null"}
	}
	return p
}

func idProperty(description string, nullable bool) map[string]any {
	p := property("integer", description, nullable)
	p["minimum"] = 0
	return p
}

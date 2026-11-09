package protocol

import "github.com/BingyanStudio/config-center-next/internal/utils"

// PaginationArgs preserves the existing list API's ordering and pagination semantics.
type PaginationArgs struct {
	Order  string `json:"order"`
	Offset int    `json:"offset"`
	Limit  *int   `json:"limit"`
}

type ApplicationIDArgs struct {
	AppID uint `json:"app_id"`
}

type VersionIDArgs struct {
	ApplicationIDArgs
	VersionID uint `json:"version_id"`
}

type SchemaIDArgs struct {
	ApplicationIDArgs
	SchemaID uint `json:"schema_id"`
}

type ConfigIDArgs struct {
	VersionIDArgs
	ConfigID uint `json:"config_id"`
}

type ListApplicationsArgs struct {
	PaginationArgs
	Name          string `json:"name"`
	AllowExternal *bool  `json:"allow_external"`
}

type CreateApplicationArgs struct {
	Name               string `json:"name"`
	DefaultVersionName string `json:"default_version_name"`
	AllowExternal      bool   `json:"allow_external"`
	K8sNamespace       string `json:"k8s_namespace"`
	K8sDeployment      string `json:"k8s_deployment"`
	Comment            string `json:"comment"`
}

type UpdateApplicationArgs struct {
	ApplicationIDArgs
	Name             utils.Option[string] `json:"name"`
	CurrentVersionID utils.Option[uint]   `json:"current_version_id"`
	AllowExternal    utils.Option[bool]   `json:"allow_external"`
	K8sNamespace     utils.Option[string] `json:"k8s_namespace"`
	K8sDeployment    utils.Option[string] `json:"k8s_deployment"`
	Comment          utils.Option[string] `json:"comment"`
}

type ListVersionsArgs struct {
	ApplicationIDArgs
	PaginationArgs
	Name string `json:"name"`
}

type CreateVersionArgs struct {
	ApplicationIDArgs
	Name          string `json:"name"`
	Comment       string `json:"comment"`
	FromVersionID *uint  `json:"from_version_id"`
}

type UpdateVersionArgs struct {
	VersionIDArgs
	Name    utils.Option[string] `json:"name"`
	Comment utils.Option[string] `json:"comment"`
}

type ListSchemasArgs struct {
	ApplicationIDArgs
	PaginationArgs
	Name string `json:"name"`
}

type CreateSchemaArgs struct {
	ApplicationIDArgs
	Name    string `json:"name"`
	Value   string `json:"value"`
	Comment string `json:"comment"`
}

type UpdateSchemaArgs struct {
	SchemaIDArgs
	Name    utils.Option[string] `json:"name"`
	Value   utils.Option[string] `json:"value"`
	Comment utils.Option[string] `json:"comment"`
}

type ListConfigsArgs struct {
	VersionIDArgs
	PaginationArgs
	Name string `json:"name"`
	Type string `json:"type"`
}

type CreateConfigArgs struct {
	VersionIDArgs
	Name     string `json:"name"`
	Type     string `json:"type"`
	Value    string `json:"value"`
	SchemaID *uint  `json:"schema_id"`
	Comment  string `json:"comment"`
}

type UpdateConfigArgs struct {
	ConfigIDArgs
	Name     utils.Option[string] `json:"name"`
	Type     utils.Option[string] `json:"type"`
	Value    utils.Option[string] `json:"value"`
	SchemaID utils.Option[*uint]  `json:"schema_id"`
	Comment  utils.Option[string] `json:"comment"`
}

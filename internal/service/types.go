package service

import (
	"github.com/BingyanStudio/config-center-next/internal/model"
	"github.com/BingyanStudio/config-center-next/internal/utils"
)

type CreateMCPAPIKeyInput struct {
	Name string `validate:"required,max=256"`
}

type CreateApplicationInput struct {
	Name               string `validate:"required,max=63"`
	DefaultVersionName string `validate:"required,max=63"`
	AllowExternal      bool
	K8sNamespace       string `validate:"max=63"`
	K8sDeployment      string `validate:"max=63"`
	Comment            string
}

type UpdateApplicationInput struct {
	Name             utils.Option[string] `validate:"max=63"`
	CurrentVersionID utils.Option[uint]
	AllowExternal    utils.Option[bool]
	K8sNamespace     utils.Option[string] `validate:"max=63"`
	K8sDeployment    utils.Option[string] `validate:"max=63"`
	Comment          utils.Option[string]
}

type CreateVersionInput struct {
	Name          string `validate:"required,max=63"`
	Comment       string
	FromVersionID *uint
}

type UpdateVersionInput struct {
	Name    utils.Option[string] `validate:"max=63"`
	Comment utils.Option[string]
}

type CreateSchemaInput struct {
	Name    string `validate:"required,max=63"`
	Value   string `validate:"required"`
	Comment string
}

type UpdateSchemaInput struct {
	Name    utils.Option[string] `validate:"max=63"`
	Value   utils.Option[string]
	Comment utils.Option[string]
}

type CreateConfigInput struct {
	Name     string `validate:"required,max=63"`
	Value    string
	Type     string `validate:"required"`
	SchemaID *uint
	Comment  string
}

type UpdateConfigInput struct {
	Name     utils.Option[string] `validate:"max=63"`
	Value    utils.Option[string]
	Type     utils.Option[string]
	SchemaID utils.Option[*uint]
	Comment  utils.Option[string]
}

type SortField struct {
	Field string
	Desc  bool
}

type ListOptions struct {
	Sort   []SortField
	Offset int
	Limit  *int
}

type ApplicationListInput struct {
	Name          string
	AllowExternal *bool
	Options       ListOptions
}

type VersionListInput struct {
	Name    string
	Options ListOptions
}

type SchemaListInput struct {
	Name    string
	Options ListOptions
}

type ConfigListInput struct {
	Name    string
	Type    string
	Options ListOptions
}

type ApplicationInfo struct {
	Application        model.Application
	CurrentVersionName *string
}

type ConfigInfo struct {
	Config     model.Config
	SchemaName *string
}

package param

type ApplicationPathParams struct {
	AppID uint `param:"app_id"`
}

type VersionPathParams struct {
	ApplicationPathParams
	VersionID uint `param:"version_id"`
}

type ConfigPathParams struct {
	VersionPathParams
	ConfigID uint `param:"config_id"`
}

type SchemaPathParams struct {
	ApplicationPathParams
	SchemaID uint `param:"schema_id"`
}

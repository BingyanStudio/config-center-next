package router

import (
	"github.com/BingyanStudio/config-center-next/internal/config"
	"github.com/BingyanStudio/config-center-next/internal/controller"
	"github.com/BingyanStudio/config-center-next/internal/mcpserver"
	"github.com/BingyanStudio/config-center-next/internal/middleware"
	"github.com/labstack/echo/v5"
)

func InitRouter(e *echo.Echo) {
	if config.C.EnableMCP {
		e.Any("/mcp", echo.WrapHandler(mcpserver.NewHandler()), middleware.MCPAuth())
	}

	clientGroup := e.Group("/client", middleware.AccessControl())
	clientGroup.GET("/:app_name", controller.ClientGetConfigs)
	clientGroup.POST("/:app_name/restart", controller.ClientRestartApplication)
	clientGroup.GET("/:app_name/:config_name", controller.ClientGetConfig)
	clientGroup.GET("/:app_name/:config_name/raw", controller.ClientGetConfigRaw)

	e.POST("/login", controller.Login, middleware.LoginRateLimiter())
	e.GET("/login/config", controller.GetOidcConfig)

	userGroup := e.Group("/user", middleware.AdminAuth())
	userGroup.GET("/api-keys", controller.GetMCPAPIKeys)
	userGroup.POST("/api-keys", controller.CreateMCPAPIKey)
	userGroup.DELETE("/api-keys/:key_id", controller.DeleteMCPAPIKey)

	adminGroup := e.Group("/admin", middleware.AdminAuth())

	applicationGroup := adminGroup.Group("/applications")
	applicationGroup.GET("", controller.GetApplications)
	applicationGroup.POST("", controller.CreateApplication)
	applicationGroup.GET("/:app_id", controller.GetApplication)
	applicationGroup.PUT("/:app_id", controller.UpdateApplication)
	applicationGroup.DELETE("/:app_id", controller.DeleteApplication)
	applicationGroup.POST("/:app_id/restart", controller.RestartApplication)

	versionGroup := applicationGroup.Group("/:app_id/versions")
	versionGroup.GET("", controller.GetVersions)
	versionGroup.POST("", controller.CreateVersion)
	versionGroup.GET("/:version_id", controller.GetVersion)
	versionGroup.PUT("/:version_id", controller.UpdateVersion)
	versionGroup.DELETE("/:version_id", controller.DeleteVersion)

	schemaGroup := applicationGroup.Group("/:app_id/schemas")
	schemaGroup.GET("", controller.GetSchemas)
	schemaGroup.POST("", controller.CreateSchema)
	schemaGroup.GET("/:schema_id", controller.GetSchema)
	schemaGroup.PUT("/:schema_id", controller.UpdateSchema)
	schemaGroup.DELETE("/:schema_id", controller.DeleteSchema)

	configGroup := versionGroup.Group("/:version_id/configs")
	configGroup.GET("", controller.GetConfigs)
	configGroup.POST("", controller.CreateConfig)
	configGroup.GET("/:config_id", controller.GetConfig)
	configGroup.PUT("/:config_id", controller.UpdateConfig)
	configGroup.DELETE("/:config_id", controller.DeleteConfig)
}

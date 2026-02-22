package router

import (
	"github.com/BingyanStudio/config-center-next/controller"
	"github.com/BingyanStudio/config-center-next/controller/param"
	"github.com/BingyanStudio/config-center-next/middleware"
	"github.com/go-playground/validator/v10"
	"github.com/labstack/echo/v4"
)

func InitRouter(e *echo.Echo) {
	e.Validator = &param.Validator{V: validator.New()}

	clientGroup := e.Group("/client", middleware.AccessControl())
	clientGroup.GET("/:app_name", controller.ClientGetConfigs)
	clientGroup.GET("/:app_name/:config_name", controller.ClientGetConfig)
	clientGroup.GET("/:app_name/:config_name/raw", controller.ClientGetConfigRaw)

	e.POST("/login", controller.Login)

	adminGroup := e.Group("/admin", middleware.AdminAuth())

	applicationGroup := adminGroup.Group("/applications")
	applicationGroup.GET("", controller.GetApplications)
	applicationGroup.POST("", controller.CreateApplication)
	applicationGroup.GET("/:app_name", controller.GetApplication)
	applicationGroup.PUT("/:app_name", controller.UpdateApplication)
	applicationGroup.DELETE("/:app_name", controller.DeleteApplication)
	applicationGroup.POST("/:app_name/restart", controller.RestartApplication)

	versionGroup := applicationGroup.Group("/:app_name/versions")
	versionGroup.GET("", controller.GetVersions)
	versionGroup.POST("", controller.CreateVersion)
	versionGroup.GET("/:version_name", controller.GetVersion)
	versionGroup.PUT("/:version_name", controller.UpdateVersion)
	versionGroup.DELETE("/:version_name", controller.DeleteVersion)

	schemaGroup := applicationGroup.Group("/:app_name/schemas")
	schemaGroup.GET("", controller.GetSchemas)
	schemaGroup.POST("", controller.CreateSchema)
	schemaGroup.GET("/:schema_name", controller.GetSchema)
	schemaGroup.PUT("/:schema_name", controller.UpdateSchema)
	schemaGroup.DELETE("/:schema_name", controller.DeleteSchema)

	configGroup := versionGroup.Group("/:version_name/configs")
	configGroup.GET("", controller.GetConfigs)
	configGroup.POST("", controller.CreateConfig)
	configGroup.GET("/:config_name", controller.GetConfig)
	configGroup.PUT("/:config_name", controller.UpdateConfig)
	configGroup.DELETE("/:config_name", controller.DeleteConfig)
}

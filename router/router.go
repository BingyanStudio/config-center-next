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

	clientGroup := e.Group("/:app_name")
	clientGroup.GET("", controller.ClientGetConfigs)
	clientGroup.GET("/:config_name", controller.ClientGetConfig)
	clientGroup.GET("/:config_name/raw", controller.ClientGetConfigRaw)

	adminGroup := e.Group("/admin")
	adminGroup.POST("/login", controller.Login)

	applicationGroup := adminGroup.Group("/applications")
	applicationGroup.Use(middleware.AdminAuth())
	applicationGroup.GET("", controller.GetApplications)
	applicationGroup.POST("", controller.CreateApplication)
	applicationGroup.GET("/:app_name", controller.GetApplication)
	applicationGroup.PUT("/:app_name", controller.UpdateApplication)
	applicationGroup.DELETE("/:app_name", controller.DeleteApplication)

	versionGroup := applicationGroup.Group("/:app_name/versions")
	versionGroup.GET("", controller.GetVersions)
	versionGroup.POST("", controller.CreateVersion)
	versionGroup.GET("/:version_name", controller.GetVersion)
	versionGroup.PUT("/:version_name", controller.UpdateVersion)
	versionGroup.DELETE("/:version_name", controller.DeleteVersion)

	configGroup := versionGroup.Group("/:version_name/configs")
	configGroup.GET("", controller.GetConfigs)
	configGroup.POST("", controller.CreateConfig)
	configGroup.GET("/:config_name", controller.GetConfig)
	configGroup.PUT("/:config_name", controller.UpdateConfig)
	configGroup.DELETE("/:config_name", controller.DeleteConfig)
}

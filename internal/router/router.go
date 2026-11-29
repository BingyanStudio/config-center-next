package router

import (
	"net/http"
	"os"
	"strings"

	"github.com/BingyanStudio/config-center-next/internal/config"
	"github.com/BingyanStudio/config-center-next/internal/controller"
	"github.com/BingyanStudio/config-center-next/internal/mcpserver"
	mymw "github.com/BingyanStudio/config-center-next/internal/middleware"
	"github.com/labstack/echo/v5"
	"github.com/labstack/echo/v5/middleware"
)

func InitRouter(e *echo.Echo) error {
	if config.C.EnableMCP {
		e.Any("/mcp", echo.WrapHandler(mcpserver.NewHandler()), mymw.MCPAuth())
	}

	clientGroup := e.Group("/client", mymw.AccessControl())
	clientGroup.GET("/:app_name", controller.ClientGetConfigs)
	clientGroup.POST("/:app_name/restart", controller.ClientRestartApplication)
	clientGroup.GET("/:app_name/:config_name", controller.ClientGetConfig)
	clientGroup.GET("/:app_name/:config_name/raw", controller.ClientGetConfigRaw)

	api := e.Group("/api")

	api.GET("/health", func(c *echo.Context) error {
		return c.String(http.StatusOK, "ok")
	})

	api.POST("/login", controller.Login, mymw.LoginRateLimiter())
	api.GET("/login/config", controller.GetOidcConfig)

	userGroup := api.Group("/user", mymw.AdminAuth())
	userGroup.GET("/api-keys", controller.GetMCPAPIKeys)
	userGroup.POST("/api-keys", controller.CreateMCPAPIKey)
	userGroup.DELETE("/api-keys/:key_id", controller.DeleteMCPAPIKey)

	adminGroup := api.Group("/admin", mymw.AdminAuth())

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

	webroot, err := os.OpenRoot("/web")
	if err != nil {
		return err
	}
	e.Use(middleware.StaticWithConfig(middleware.StaticConfig{
		Skipper: func(c *echo.Context) bool {
			r := c.Request()
			if r.Method != http.MethodGet && r.Method != http.MethodHead {
				return true
			}
			prefix, _, _ := strings.Cut(strings.TrimPrefix(r.URL.Path, "/"), "/")
			return prefix == "api" || prefix == "client" || r.URL.Path == "/mcp"
		},
		Filesystem: webroot.FS(),
		HTML5:      true,
	}))

	return nil
}

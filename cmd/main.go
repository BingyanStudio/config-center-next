package main

import (
	mymw "github.com/BingyanStudio/config-center-next/internal/middleware"
	"github.com/BingyanStudio/config-center-next/internal/router"
	rpcserver "github.com/BingyanStudio/config-center-next/internal/rpc/server"
	"github.com/labstack/echo/v5"
	"github.com/labstack/echo/v5/middleware"
	"github.com/sirupsen/logrus"
)

func main() {
	e := echo.New()

	e.Use(middleware.CORS("*"))
	e.Use(middleware.RequestID())
	e.Use(middleware.Gzip())
	e.Use(mymw.Logger())

	e.IPExtractor = echo.ExtractIPFromRealIPHeader()

	if err := router.InitRouter(e); err != nil {
		logrus.Fatalf("failed to init http router: %v", err)
	}

	if err := rpcserver.InitRPCServer(); err != nil {
		logrus.Fatalf("failed to init rpc server: %v", err)
	}

	logrus.Fatal(e.Start(":8080"))
}

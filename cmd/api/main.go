package main

import (
	"fmt"
	"log"
	"path/filepath"
	"strings"
	"wecomerz-be/configs"

	"github.com/labstack/echo/v4"
	"github.com/labstack/echo/v4/middleware"
	echoSwagger "github.com/swaggo/echo-swagger"

	_ "wecomerz-be/docs"
)

func main() {
	// define core entities
	CONFIG := configs.LoadConfig()
	// DB, _ := pgsql.Connection(CONFIG)
	e := echo.New()

	// cors handler
	e.Use(middleware.CORSWithConfig(middleware.CORSConfig{
		AllowOrigins: []string{"*"},
		AllowHeaders: []string{"*"},
		AllowMethods: []string{"GET", "POST", "PUT", "DELETE", "OPTIONS"},
	}))

	// serve static file
	cdnPath, err := filepath.Abs("./cdn")
	if err != nil {
		log.Fatal("Failed to resolve CDN path:", err)
	}
	e.Static("/cdn", cdnPath)

	// load swagger only for "development" environment
	if strings.ToLower(CONFIG.Env) == "development" {
		// @securityDefinitions.apikey BearerAuth
		// @in header
		// @name Authorization
		// @description Type "Bearer " followed by a space and JWT token.
		e.GET("/docs/*", echoSwagger.WrapHandler)
	}

	// initialize rest:route
	// routev1.Routes(e, DB)

	// and run applications
	e.Logger.Fatal(e.Start(fmt.Sprintf(":%v", CONFIG.AppPort)))
}

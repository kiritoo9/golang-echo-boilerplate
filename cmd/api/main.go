package main

import (
	"fmt"
	"log"
	"path/filepath"
	"strings"
	"wecomerz-be/configs"
	"wecomerz-be/internal/bootstrap"

	"github.com/labstack/echo/v4/middleware"
	echoSwagger "github.com/swaggo/echo-swagger"

	_ "wecomerz-be/docs"
)

func main() {
	CONFIG := configs.LoadConfig()
	app := bootstrap.NewApp(&CONFIG)

	// cors handler
	app.Echo.Use(middleware.CORSWithConfig(middleware.CORSConfig{
		AllowOrigins: []string{"*"},
		AllowHeaders: []string{"*"},
		AllowMethods: []string{"GET", "POST", "PUT", "DELETE", "OPTIONS"},
	}))

	// serve static file
	cdnPath, err := filepath.Abs("./cdn")
	if err != nil {
		log.Fatal("Failed to resolve CDN path:", err)
	}
	app.Echo.Static("/cdn", cdnPath)

	// load swagger only for "development" environment
	if strings.ToLower(CONFIG.Env) == "development" {
		// @securityDefinitions.apikey BearerAuth
		// @in header
		// @name Authorization
		// @description Type "Bearer " followed by a space and JWT token.
		app.Echo.GET("/docs/*", echoSwagger.WrapHandler)
	}

	// and run applications
	app.Echo.Logger.Fatal(app.Echo.Start(fmt.Sprintf(":%v", CONFIG.AppPort)))
}

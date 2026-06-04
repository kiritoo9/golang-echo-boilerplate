package main

import (
	"fmt"
	"log"
	"path/filepath"
	"strings"
	"wecomerz-be/configs"
	"wecomerz-be/internal/bootstrap"
	"wecomerz-be/pkg/logger"
	wecomerzMiddleware "wecomerz-be/pkg/middleware"

	"github.com/labstack/echo/v4/middleware"
	echoSwagger "github.com/swaggo/echo-swagger"

	_ "wecomerz-be/docs"
	docs "wecomerz-be/docs"
)

// @title Wecomerz Backend API
// @version 1.0
// @description This is the Wecomerz backend API server.
// @termsOfService http://swagger.io/terms/

// @contact.name API Support
// @contact.url http://www.swagger.io/support
// @contact.email support@swagger.io

// @license.name Apache 2.0
// @license.url http://www.apache.org/licenses/LICENSE-2.0.html

// @BasePath /api

// @securityDefinitions.apikey BearerAuth
// @in header
// @name Authorization
// @description Type "Bearer " followed by a space and JWT token.

func main() {
	CONFIG := configs.LoadConfig()

	// Initialize logger
	logLevel := "INFO"
	if strings.ToLower(CONFIG.Env) == "development" {
		logLevel = "DEBUG"
	}
	logger.InitLogger(logLevel)
	defer logger.Sync()

	// Set swagger host dynamically based on environment
	swaggerHost := "0.0.0.0:" + CONFIG.AppPort
	docs.SwaggerInfo.Host = swaggerHost

	app := bootstrap.NewApp(&CONFIG)

	// security headers middleware
	app.Echo.Use(wecomerzMiddleware.SecurityHeaders)

	// request body size limit (2MB)
	app.Echo.Use(middleware.BodyLimit("2M"))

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
		app.Echo.GET("/docs/*", echoSwagger.WrapHandler)
	}

	// and run applications
	app.Echo.Logger.Fatal(app.Echo.Start(fmt.Sprintf(":%v", CONFIG.AppPort)))
}

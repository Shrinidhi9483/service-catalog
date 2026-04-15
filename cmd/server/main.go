// @title Service Catalog API
// @version 1.0
// @description API for managing service catalog - list, search, create, update, delete services and their versions.
// @host localhost:8000
// @BasePath /
package main

import (
	"context"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/labstack/echo/v4"
	echomw "github.com/labstack/echo/v4/middleware"
	echoSwagger "github.com/swaggo/echo-swagger"

	"github.com/shrinidhi/service-catalog/internal/cache"
	"github.com/shrinidhi/service-catalog/internal/config"
	"github.com/shrinidhi/service-catalog/internal/handler"
	"github.com/shrinidhi/service-catalog/internal/logger"
	"github.com/shrinidhi/service-catalog/internal/repository"
	"github.com/shrinidhi/service-catalog/internal/service"

	_ "github.com/shrinidhi/service-catalog/docs"
)

func main() {
	cfg := config.Load()
	logger.Init(os.Getenv("APP_ENV"))
	log := logger.Log

	// Database
	db, err := repository.NewDB(cfg.Database)
	if err != nil {
		log.Fatalf("database init: %v", err)
	}

	// Redis cache (optional — degrades gracefully)
	var c cache.Cache
	c, err = cache.NewRedisCache(cfg.Redis)
	if err != nil {
		log.Warnf("redis unavailable, running without cache: %v", err)
		c = nil
	}

	// Layers
	repo := repository.NewServiceRepository(db)
	userRepo := repository.NewUserRepository(db)
	svc := service.NewServiceService(repo, c)
	authSvc := service.NewAuthService(userRepo, cfg.JWT)
	svcHandler := handler.NewServiceHandler(svc)
	authHandler := handler.NewAuthHandler(authSvc)

	// Echo HTTP server
	e := echo.New()
	e.HideBanner = true
	e.Use(echomw.Recover())
	e.Use(echomw.RequestID())
	e.Use(echomw.CORSWithConfig(echomw.CORSConfig{
		AllowOrigins: []string{"*"},
		AllowMethods: []string{"GET", "POST", "PUT", "DELETE", "OPTIONS"},
	}))

	// Health check
	e.GET("/health", func(c echo.Context) error {
		return c.JSON(200, map[string]string{"status": "ok"})
	})

	// Swagger docs
	e.GET("/swagger/*", echoSwagger.WrapHandler)

	// API routes — authentication, authorization, and rate limiting
	// are handled by Kong (see kong/kong.yml).
	api := e.Group("/api/v1")

	// Auth endpoints (public — Kong rate-limits these)
	api.POST("/auth/register", authHandler.Register)
	api.POST("/auth/login", authHandler.Login)
	api.POST("/auth/refresh", authHandler.RefreshToken)

	// Service endpoints
	api.GET("/services", svcHandler.ListServices)
	api.GET("/services/:id", svcHandler.GetService)
	api.GET("/services/:id/versions", svcHandler.GetServiceVersions)
	api.POST("/services", svcHandler.CreateService)
	api.PUT("/services/:id", svcHandler.UpdateService)
	api.DELETE("/services/:id", svcHandler.DeleteService)
	api.POST("/services/:id/versions", svcHandler.CreateServiceVersion)

	// Start HTTP server
	go func() {
		log.Infof("HTTP server listening on :%s", cfg.Server.HTTPPort)
		if err := e.Start(":" + cfg.Server.HTTPPort); err != nil {
			log.Infof("HTTP server shutting down: %v", err)
		}
	}()

	// Graceful shutdown
	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit
	log.Info("shutting down servers...")

	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	if err := e.Shutdown(ctx); err != nil {
		log.Errorf("http shutdown: %v", err)
	}
}

package main

import (
	"fmt"
	"log"
	"os"

	"github.com/google/uuid"
	"github.com/shrinidhi/service-catalog/internal/config"
	"github.com/shrinidhi/service-catalog/internal/models"
	"github.com/shrinidhi/service-catalog/internal/repository"
)

func main() {
	cfg := config.LoadForSeed()
	db, err := repository.NewDB(cfg.Database)
	if err != nil {
		log.Fatalf("db: %v", err)
	}

	services := []models.Service{
		{ID: uuid.New(), Name: "Authentication Service", Description: "Central OAuth 2.0 and JWT token issuer. Handles user authentication, token generation, validation, and refresh. Integrates with Kong JWT plugin for API request verification."},
		{ID: uuid.New(), Name: "User Profile Service", Description: "User profile management API. Provides endpoints for CRUD operations on user accounts, roles, permissions, and metadata. Secured with JWT tokens via Kong authentication plugin."},
		{ID: uuid.New(), Name: "API Gateway Core", Description: "Kong API Gateway instance. Routes HTTP/HTTPS requests to backend services with middleware support (rate limiting, request transformation, logging). Manages consumer ACLs and JWT secrets."},
		{ID: uuid.New(), Name: "Rate Limiting Service", Description: "Advanced rate limiting and quota management across multiple time windows (second, minute, hour). Tracks usage per consumer and API endpoint. Backed by Redis for distributed state."},
		{ID: uuid.New(), Name: "Request Logger", Description: "Centralized HTTP request/response logging service. Captures headers, body, status codes, latency metrics. Integrates with Kong logging plugin for production traffic analysis."},
		{ID: uuid.New(), Name: "Service Registry", Description: "Dynamic service discovery and health checking. Maintains catalog of backend services with load balancing endpoints. Kong updates routes based on service availability."},
		{ID: uuid.New(), Name: "Cache Manager", Description: "Distributed caching layer backed by Redis. Stores API responses, session data, and computed results. Reduces backend load with configurable TTLs and invalidation strategies."},
		{ID: uuid.New(), Name: "Monitoring & Alerts", Description: "Real-time monitoring dashboard and alerting service. Tracks API performance metrics (latency p95/p99, error rates). Sends alerts on service degradation or threshold breaches."},
		{ID: uuid.New(), Name: "Request Transformer", Description: "Request/response transformation middleware. Modifies headers, rewrites URLs, transforms payload formats. Enables protocol translation (REST to gRPC, JSON to XML) transparently."},
		{ID: uuid.New(), Name: "API Documentation", Description: "Interactive API documentation portal with Swagger/OpenAPI specs. Auto-generates docs from service definitions. Provides sandbox testing environment for API consumers."},
	}

	repo := repository.NewServiceRepository(db)

	for i := range services {
		if err := repo.Create(&services[i]); err != nil {
			fmt.Fprintf(os.Stderr, "skip %s: %v\n", services[i].Name, err)
			continue
		}
		// Add 3 versions to each service
		for v := 1; v <= 3; v++ {
			ver := models.Version{
				ID:        uuid.New(),
				ServiceID: services[i].ID,
				Version:   fmt.Sprintf("%d.0.0", v),
				Changelog: fmt.Sprintf("Version %d release", v),
			}
			if err := repo.CreateVersion(&ver); err != nil {
				fmt.Fprintf(os.Stderr, "version err: %v\n", err)
			}
		}
		fmt.Printf("seeded: %s\n", services[i].Name)
	}

	fmt.Println("seed complete")
}

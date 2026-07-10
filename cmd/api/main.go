package main

import (
	"database/sql"
	"fmt"
	"log"
	"subscription-service/docs"

	_ "github.com/lib/pq"

	"subscription-service/internal/config"
	"subscription-service/internal/handler"
	"subscription-service/internal/repository"
	"subscription-service/internal/routes"
	"subscription-service/internal/service"
)

// @title           Subscription Service API
// @version         1.0
// @description     REST API for aggregating user subscription data.
// @host            localhost:8080
// @BasePath        /api/v1

func main() {

	cfg := config.Load()

	dsn := fmt.Sprintf("host=%s port=%d user=%s password=%s dbname=%s sslmode=disable",
		cfg.DBHost, cfg.DBPort, cfg.DBUser, cfg.DBPassword, cfg.DBName,
	)

	db, err := sql.Open("postgres", dsn)
	if err != nil {
		log.Fatalf("Failed to open database connection: %v", err)
	}
	defer db.Close()

	if err := db.Ping(); err != nil {
		log.Fatalf("Database is unreachable: %v", err)
	}

	docs.SwaggerInfo.Title = "Subscription Service API"
	docs.SwaggerInfo.Description = "REST API for aggregating user subscription data."
	docs.SwaggerInfo.Version = "1.0"
	docs.SwaggerInfo.Host = "localhost:8080"
	docs.SwaggerInfo.BasePath = "/api/v1"

	repo := repository.NewSubscriptionsRepo(db)
	subService := service.NewSubscriptionService(repo)
	h := handler.NewSubscriptionsHandler(subService)
	r := routes.SetupRouter(h)

	log.Println("Server is running on port :8080...")
	if err := r.Run(":8080"); err != nil {
		log.Fatalf("Failed to start server: %v", err)
	}
}

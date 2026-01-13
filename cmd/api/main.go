package main

import (
	"log"
	"time"

	"github-repo-tracker/config"
	"github-repo-tracker/internal/handler"
	"github-repo-tracker/internal/kafka"
	"github-repo-tracker/internal/service"
	"github-repo-tracker/pkg/database"

	"github.com/gofiber/fiber/v2"
	"github.com/patrickmn/go-cache"
)

func main() {
	cfg, err := config.LoadConfig()
	if err != nil {
		log.Fatalf("Failed to load config: %v", err)
	}

	db := database.Connect(cfg)

	kp := kafka.NewProducer(cfg)
	if err != nil {
		log.Fatalf("Failed to create Kafka producer: %v", err)
	}
	defer kp.Close()

	c := cache.New(5*time.Minute, 10*time.Minute)

	repoService := service.NewRepoService(db, kp, c, cfg.GitHub.Token)

	h := handler.NewHandler(repoService)

	app := fiber.New()

	app.Post("/repos", h.RegisterRepo)
	app.Get("/repos", h.ListRepos)
	app.Post("/repos/:id/sync", h.SyncRepo)
	app.Get("/repos/:id/issues", h.GetIssues)

	log.Printf("Starting server on %s", cfg.App.Port)
	if err := app.Listen(cfg.App.Port); err != nil {
		log.Fatalf("Failed to start server: %v", err)
	}
}

package main

import (
	"fmt"
	"log"

	"github.com/gofiber/fiber/v2"
	"github.com/groundcovercom/outkast/internal/api"
	"github.com/groundcovercom/outkast/internal/config"
	"github.com/groundcovercom/outkast/internal/db"

	// Import scrapers to register them
	_ "github.com/groundcovercom/outkast/internal/scrapers/anthropic"
	_ "github.com/groundcovercom/outkast/internal/scrapers/azure"
	_ "github.com/groundcovercom/outkast/internal/scrapers/gcp"
	_ "github.com/groundcovercom/outkast/internal/scrapers/github"
	_ "github.com/groundcovercom/outkast/internal/scrapers/jumpcloud"
	_ "github.com/groundcovercom/outkast/internal/scrapers/okta"
	_ "github.com/groundcovercom/outkast/internal/scrapers/openai"
	_ "github.com/groundcovercom/outkast/internal/scrapers/quay"
	_ "github.com/groundcovercom/outkast/internal/scrapers/stripe"

	// Import notifiers package to initialize
	"github.com/groundcovercom/outkast/internal/notifiers"
)

func main() {
	// Load configuration
	cfg, err := config.Load()
	if err != nil {
		log.Fatal("Failed to load config:", err)
	}

	// Initialize notifiers
	notifiers.Initialize()

	// Connect to database
	database, err := db.Connect(cfg.DatabasePath)
	if err != nil {
		log.Fatal("Failed to connect to database:", err)
	}
	defer database.Close()

	// Always run migrations on startup (idempotent - skips already applied)
	log.Println("Running database migrations...")
	if err := database.RunMigrations(); err != nil {
		log.Fatal("Failed to run migrations:", err)
	}

	// Create Fiber app
	app := fiber.New(fiber.Config{
		AppName: "Outkast API",
	})

	// Setup routes
	api.SetupRoutes(app, database.DB)

	// Start server
	port := cfg.Port
	log.Printf("🚀 Server starting on port %s\n", port)
	if err := app.Listen(fmt.Sprintf(":%s", port)); err != nil {
		log.Fatal("Failed to start server:", err)
	}
}

package api

import (
	"database/sql"
	"os"
	"path/filepath"

	"github.com/gofiber/fiber/v2"
	"github.com/groundcovercom/outkast/internal/api/handlers"
	"github.com/groundcovercom/outkast/internal/api/middleware"
	"github.com/groundcovercom/outkast/internal/db/queries"
)

func SetupRoutes(app *fiber.App, db *sql.DB) {
	// Middleware
	app.Use(middleware.Logger())
	app.Use(middleware.CORS())

	// Initialize queries
	vendorQueries := queries.NewVendorQueries(db)
	notifierQueries := queries.NewNotifierQueries(db)

	// Initialize handlers
	vendorHandler := handlers.NewVendorHandler(vendorQueries)
	notifierHandler := handlers.NewNotifierHandler(notifierQueries)

	// API routes
	api := app.Group("/api")

	// Health check
	api.Get("/health", func(c *fiber.Ctx) error {
		return c.JSON(fiber.Map{
			"status":  "ok",
			"service": "outkast-api",
		})
	})

	// Vendors
	api.Get("/vendors", vendorHandler.GetAll)
	api.Get("/vendors/:id", vendorHandler.GetByID)

	// Notifiers
	api.Post("/notifiers", notifierHandler.Create)
	api.Get("/notifiers", notifierHandler.GetAll)
	api.Post("/notifiers/test", notifierHandler.TestConfig)
	api.Post("/notifiers/:id/test", notifierHandler.Test)
	api.Delete("/notifiers", notifierHandler.Delete)

	// Serve static files from frontend/dist if in production mode
	// Try Docker path first, then fall back to local dev path
	distPath := filepath.Join("frontend", "dist")
	if _, err := os.Stat(distPath); err != nil {
		// Try relative path for local development
		distPath = filepath.Join("..", "frontend", "dist")
	}

	if _, err := os.Stat(distPath); err == nil {
		// Serve static assets from /assets directory
		assetsPath := filepath.Join(distPath, "assets")
		app.Static("/assets", assetsPath)

		// Serve index.html for all other routes (SPA support)
		app.Use("*", func(c *fiber.Ctx) error {
			// Don't serve index.html for API routes
			if len(c.Path()) >= 4 && c.Path()[:4] == "/api" {
				return c.Next()
			}
			return c.SendFile(filepath.Join(distPath, "index.html"))
		})
	}
}

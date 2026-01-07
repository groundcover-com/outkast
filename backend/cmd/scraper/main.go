package main

import (
	"context"
	"database/sql"
	"log"
	"time"

	"github.com/google/uuid"
	"github.com/groundcovercom/outkast/internal/config"
	"github.com/groundcovercom/outkast/internal/db"
	"github.com/groundcovercom/outkast/internal/db/models"
	"github.com/groundcovercom/outkast/internal/db/queries"
	"github.com/groundcovercom/outkast/internal/notifiers"
	"github.com/groundcovercom/outkast/internal/scrapers"

	// Import scrapers to register them
	_ "github.com/groundcovercom/outkast/internal/scrapers/anthropic"
	_ "github.com/groundcovercom/outkast/internal/scrapers/azure"
	_ "github.com/groundcovercom/outkast/internal/scrapers/cloudflare"
	_ "github.com/groundcovercom/outkast/internal/scrapers/gcp"
	_ "github.com/groundcovercom/outkast/internal/scrapers/github"
	_ "github.com/groundcovercom/outkast/internal/scrapers/jumpcloud"
	_ "github.com/groundcovercom/outkast/internal/scrapers/linear"
	_ "github.com/groundcovercom/outkast/internal/scrapers/okta"
	_ "github.com/groundcovercom/outkast/internal/scrapers/openai"
	_ "github.com/groundcovercom/outkast/internal/scrapers/quay"
	_ "github.com/groundcovercom/outkast/internal/scrapers/stripe"
)

type ScraperService struct {
	db              *sql.DB
	notifierQueries *queries.NotifierQueries
	vendorQueries   *queries.VendorQueries
}

func main() {
	// Initialize notifiers
	notifiers.Initialize()

	// Load configuration
	cfg, err := config.Load()
	if err != nil {
		log.Fatal("Failed to load config:", err)
	}

	// Connect to database
	database, err := db.Connect(cfg.DatabasePath)
	if err != nil {
		log.Fatal("Failed to connect to database:", err)
	}
	defer database.Close()

	// Initialize service
	service := &ScraperService{
		db:              database.DB,
		notifierQueries: queries.NewNotifierQueries(database.DB),
		vendorQueries:   queries.NewVendorQueries(database.DB),
	}

	log.Println("🔍 Scraper service started")
	log.Printf("Checking vendors every %d seconds\n", cfg.ScraperInterval)

	// Run scraper loop
	ticker := time.NewTicker(time.Duration(cfg.ScraperInterval) * time.Second)
	defer ticker.Stop()

	// Run immediately on start
	service.runScrapers()

	// Then run on interval
	for range ticker.C {
		service.runScrapers()
	}
}

func (s *ScraperService) runScrapers() {
	log.Println("Running scrapers...")

	allScrapers := scrapers.GetAll()

	for _, scraper := range allScrapers {
		go s.processScraper(scraper)
	}
}

func (s *ScraperService) processScraper(scraper scrapers.Scraper) {
	ctx, cancel := context.WithTimeout(context.Background(), 60*time.Second)
	defer cancel()

	vendorID := scraper.GetVendorID()

	log.Printf("Scraping %s...\n", vendorID)

	result, err := scraper.Scrape(ctx)
	if err != nil {
		log.Printf("Error scraping %s: %v\n", vendorID, err)
		return
	}

	log.Printf("%s status: %s, incidents: %d\n", vendorID, result.Status, len(result.Incidents))

	// Process incidents
	for _, incident := range result.Incidents {
		s.processIncident(vendorID, incident)
	}
}

func (s *ScraperService) processIncident(vendorID string, incident scrapers.Incident) {
	// Check if outage already exists
	query := `
		SELECT id FROM outages 
		WHERE vendor_id = ? 
		AND title = ? 
		AND resolved_at IS NULL
		LIMIT 1
	`

	var existingID string
	err := s.db.QueryRow(query, vendorID, incident.Title).Scan(&existingID)

	if err != nil && err != sql.ErrNoRows {
		log.Printf("Error checking existing outage: %v\n", err)
		return
	}

	if existingID != "" {
		// Outage already exists
		if incident.ResolvedAt != nil {
			// Mark as resolved
			updateQuery := `
				UPDATE outages 
				SET resolved_at = datetime('now'), updated_at = datetime('now')
				WHERE id = ?
			`
			if _, err := s.db.Exec(updateQuery, existingID); err != nil {
				log.Printf("Error updating outage: %v\n", err)
				return
			}
			log.Printf("Marked outage %s as resolved\n", existingID)

			// Send resolution notification
			s.sendNotifications(existingID, vendorID, true)
		}
		return
	}

	// Skip if incident is already resolved
	if incident.ResolvedAt != nil {
		return
	}

	// Create new outage
	outageID := uuid.New().String()
	insertQuery := `
		INSERT INTO outages (id, vendor_id, title, description, severity, status, started_at, created_at, updated_at)
		VALUES (?, ?, ?, ?, ?, ?, ?, datetime('now'), datetime('now'))
	`

	_, err = s.db.Exec(insertQuery,
		outageID,
		vendorID,
		incident.Title,
		incident.Description,
		incident.Severity,
		incident.Status,
		incident.StartedAt,
	)

	if err != nil {
		log.Printf("Error creating outage: %v\n", err)
		return
	}

	log.Printf("Created new outage: %s for vendor: %s\n", outageID, vendorID)

	// Send notifications
	s.sendNotifications(outageID, vendorID, false)
}

func (s *ScraperService) sendNotifications(outageID, vendorID string, isResolved bool) {
	// Get vendor details
	vendor, err := s.vendorQueries.GetByID(vendorID)
	if err != nil {
		log.Printf("Error fetching vendor: %v\n", err)
		return
	}

	// Get outage details
	var outage models.Outage
	query := `
		SELECT id, vendor_id, title, description, severity, status, started_at, resolved_at, created_at, updated_at
		FROM outages
		WHERE id = ?
	`
	err = s.db.QueryRow(query, outageID).Scan(
		&outage.ID,
		&outage.VendorID,
		&outage.Title,
		&outage.Description,
		&outage.Severity,
		&outage.Status,
		&outage.StartedAt,
		&outage.ResolvedAt,
		&outage.CreatedAt,
		&outage.UpdatedAt,
	)
	if err != nil {
		log.Printf("Error fetching outage: %v\n", err)
		return
	}

	// Get notifiers subscribed to this vendor
	notifiersList, err := s.notifierQueries.GetByVendorID(vendorID)
	if err != nil {
		log.Printf("Error fetching notifiers: %v\n", err)
		return
	}

	if len(notifiersList) == 0 {
		log.Printf("No notifiers configured for vendor: %s\n", vendorID)
		return
	}

	// Send to each notifier
	for _, notifierModel := range notifiersList {
		go s.sendToNotifier(notifierModel, vendor, &outage, isResolved)
	}
}

func (s *ScraperService) sendToNotifier(notifierModel models.Notifier, vendor *models.Vendor, outage *models.Outage, isResolved bool) {
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()

	notifier, err := notifiers.Get(notifierModel.Type)
	if err != nil {
		log.Printf("Error getting notifier type %s: %v\n", notifierModel.Type, err)
		return
	}

	event := &models.OutageEvent{
		Vendor:     *vendor,
		Outage:     *outage,
		IsResolved: isResolved,
	}

	err = notifier.Send(ctx, &notifierModel, event)

	// Record notification
	notificationID := uuid.New().String()
	success := err == nil
	errorMsg := ""
	if err != nil {
		errorMsg = err.Error()
		log.Printf("Failed to send notification to %s (%s): %v\n", notifierModel.Name, notifierModel.Type, err)
	} else {
		log.Printf("Sent notification to %s (%s) for outage: %s\n", notifierModel.Name, notifierModel.Type, outage.ID)
	}

	insertQuery := `
		INSERT INTO notifications (id, outage_id, notifier_id, success, error, sent_at)
		VALUES (?, ?, ?, ?, ?, datetime('now'))
		ON CONFLICT(outage_id, notifier_id) DO UPDATE SET
			success = excluded.success,
			error = excluded.error,
			sent_at = excluded.sent_at
	`

	_, err = s.db.Exec(insertQuery, notificationID, outage.ID, notifierModel.ID, success, errorMsg)
	if err != nil {
		log.Printf("Error recording notification: %v\n", err)
	}
}

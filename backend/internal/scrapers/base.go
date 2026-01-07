package scrapers

import (
	"context"
	"time"

	"github.com/groundcovercom/outkast/internal/db/models"
)

// ScraperResult represents the result of a scrape operation
type ScraperResult struct {
	Status      models.OutageStatus
	Incidents   []Incident
	LastChecked time.Time
}

// Incident represents an incident found during scraping
type Incident struct {
	Title       string
	Description string
	Severity    models.OutageSeverity
	Status      models.OutageStatus
	StartedAt   time.Time
	ResolvedAt  *time.Time
}

// Scraper interface that all vendor scrapers must implement
type Scraper interface {
	// GetVendorID returns the unique identifier for this vendor
	GetVendorID() string

	// Scrape fetches the current status from the vendor's status page
	Scrape(ctx context.Context) (*ScraperResult, error)

	// GetInterval returns how often this scraper should run
	GetInterval() time.Duration
}

// BaseScraper provides common functionality for scrapers
type BaseScraper struct {
	VendorID string
	Interval time.Duration
}

func (b *BaseScraper) GetVendorID() string {
	return b.VendorID
}

func (b *BaseScraper) GetInterval() time.Duration {
	if b.Interval == 0 {
		return 5 * time.Minute // Default interval
	}
	return b.Interval
}

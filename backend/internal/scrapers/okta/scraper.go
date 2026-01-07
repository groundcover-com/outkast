package okta

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"regexp"
	"time"

	"github.com/groundcovercom/outkast/internal/db/models"
	"github.com/groundcovercom/outkast/internal/scrapers"
)

type OktaScraper struct {
	scrapers.BaseScraper
	client *http.Client
}

// Okta embeds incident data as JSON in HTML span elements
type oktaIncident struct {
	ID            string `json:"Id"`
	Name          string `json:"Name"`
	Status        string `json:"Status__c"`
	Category      string `json:"Category__c"`
	Title         string `json:"Incident_Title__c"`
	Log           string `json:"Log__c"`
	StartDate     string `json:"Start_Date__c"`
	EndDate       string `json:"End_Date__c"`
	StartTime     string `json:"Start_Time__c"`
	LastUpdated   string `json:"Last_Updated__c"`
	ImpactedCells string `json:"Impacted_Cells__c"`
}

func init() {
	scraper := &OktaScraper{
		BaseScraper: scrapers.BaseScraper{
			VendorID: "okta",
			Interval: 5 * time.Minute,
		},
		client: &http.Client{Timeout: 30 * time.Second},
	}
	scrapers.Register("okta", scraper)
}

func (o *OktaScraper) Scrape(ctx context.Context) (*scrapers.ScraperResult, error) {
	req, err := http.NewRequestWithContext(ctx, "GET", "https://status.okta.com", nil)
	if err != nil {
		return nil, fmt.Errorf("failed to create request: %w", err)
	}

	// Set User-Agent to avoid potential blocking
	req.Header.Set("User-Agent", "Mozilla/5.0 (compatible; StatusMonitor/1.0)")

	resp, err := o.client.Do(req)
	if err != nil {
		return nil, fmt.Errorf("failed to fetch status: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("unexpected status code: %d", resp.StatusCode)
	}

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, fmt.Errorf("failed to read response body: %w", err)
	}

	// Extract incidents JSON from HTML
	// Pattern: data-id="incidents">[JSON_ARRAY]<
	incidentsRegex := regexp.MustCompile(`data-id="incidents">\s*(\[.*?\])\s*<`)
	matches := incidentsRegex.FindSubmatch(body)

	var incidents []oktaIncident
	if len(matches) > 1 {
		if err := json.Unmarshal(matches[1], &incidents); err != nil {
			return nil, fmt.Errorf("failed to parse incidents JSON: %w", err)
		}
	}

	result := &scrapers.ScraperResult{
		Status:      models.StatusOperational,
		Incidents:   make([]scrapers.Incident, 0),
		LastChecked: time.Now(),
	}

	// Process incidents - only include unresolved ones
	for _, inc := range incidents {
		if inc.Status == "Resolved" {
			continue
		}

		incident := scrapers.Incident{
			Title:       inc.Title,
			Description: inc.Log,
			Severity:    o.mapSeverity(inc.Category),
			Status:      o.mapStatus(inc.Status),
			StartedAt:   o.parseTime(inc.StartTime, inc.StartDate),
		}

		// Update overall status based on active incidents
		if result.Status == models.StatusOperational {
			result.Status = incident.Status
		}

		result.Incidents = append(result.Incidents, incident)
	}

	return result, nil
}

func (o *OktaScraper) mapSeverity(category string) models.OutageSeverity {
	switch category {
	case "Service Disruption":
		return models.SeverityCritical
	case "Service Degradation":
		return models.SeverityMajor
	case "Informational":
		return models.SeverityMinor
	default:
		return models.SeverityMinor
	}
}

func (o *OktaScraper) mapStatus(status string) models.OutageStatus {
	switch status {
	case "Resolved":
		return models.StatusOperational
	case "Investigating":
		return models.StatusMajorOutage
	case "Identified":
		return models.StatusPartialOutage
	case "Monitoring":
		return models.StatusDegradedPerformance
	default:
		return models.StatusPartialOutage
	}
}

func (o *OktaScraper) parseTime(isoTime, dateStr string) time.Time {
	// Try ISO time first (e.g., "2025-12-26T08:30:00.000+0000")
	if isoTime != "" {
		t, err := time.Parse("2006-01-02T15:04:05.000-0700", isoTime)
		if err == nil {
			return t
		}
		// Try alternative format
		t, err = time.Parse("2006-01-02T15:04:05.000+0000", isoTime)
		if err == nil {
			return t
		}
	}

	// Fall back to date string (e.g., "2025-12-26")
	if dateStr != "" {
		t, err := time.Parse("2006-01-02", dateStr)
		if err == nil {
			return t
		}
	}

	return time.Now()
}

package gcp

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"time"

	"github.com/groundcovercom/outkast/internal/db/models"
	"github.com/groundcovercom/outkast/internal/scrapers"
)

type GCPScraper struct {
	scrapers.BaseScraper
	client *http.Client
}

type gcpStatusResponse struct {
	Page struct {
		ID        string `json:"id"`
		Name      string `json:"name"`
		UpdatedAt string `json:"updated_at"`
	} `json:"page"`
	Status struct {
		Indicator   string `json:"indicator"`
		Description string `json:"description"`
	} `json:"status"`
	Incidents []struct {
		ID              string `json:"id"`
		Name            string `json:"name"`
		Status          string `json:"status"`
		Impact          string `json:"impact"`
		CreatedAt       string `json:"created_at"`
		UpdatedAt       string `json:"updated_at"`
		ResolvedAt      string `json:"resolved_at,omitempty"`
		IncidentUpdates []struct {
			Body      string `json:"body"`
			Status    string `json:"status"`
			CreatedAt string `json:"created_at"`
		} `json:"incident_updates"`
	} `json:"incidents"`
}

func init() {
	scraper := &GCPScraper{
		BaseScraper: scrapers.BaseScraper{
			VendorID: "gcp",
			Interval: 5 * time.Minute,
		},
		client: &http.Client{Timeout: 30 * time.Second},
	}
	scrapers.Register("gcp", scraper)
}

func (g *GCPScraper) Scrape(ctx context.Context) (*scrapers.ScraperResult, error) {
	req, err := http.NewRequestWithContext(ctx, "GET", "https://status.cloud.google.com/incidents.json", nil)
	if err != nil {
		return nil, fmt.Errorf("failed to create request: %w", err)
	}

	resp, err := g.client.Do(req)
	if err != nil {
		return nil, fmt.Errorf("failed to fetch status: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("unexpected status code: %d", resp.StatusCode)
	}

	var incidents []struct {
		ID               string `json:"id"`
		Number           string `json:"number"`
		Begin            string `json:"begin"`
		End              string `json:"end,omitempty"`
		ExternalDesc     string `json:"external_desc"`
		ServiceName      string `json:"service_name"`
		Severity         string `json:"severity"`
		StatusImpact     string `json:"status_impact"`
		MostRecentUpdate struct {
			Text    string `json:"text"`
			Created string `json:"created"`
		} `json:"most_recent_update"`
	}

	if err := json.NewDecoder(resp.Body).Decode(&incidents); err != nil {
		return nil, fmt.Errorf("failed to decode response: %w", err)
	}

	result := &scrapers.ScraperResult{
		Status:      models.StatusOperational,
		Incidents:   make([]scrapers.Incident, 0),
		LastChecked: time.Now(),
	}

	// Check for active incidents
	hasIncidents := false
	for _, inc := range incidents {
		if inc.End == "" { // Active incident
			hasIncidents = true
			incident := scrapers.Incident{
				Title:       fmt.Sprintf("%s - %s", inc.ServiceName, inc.ExternalDesc),
				Description: inc.MostRecentUpdate.Text,
				Severity:    g.mapSeverity(inc.Severity),
				Status:      g.mapStatus(inc.StatusImpact),
				StartedAt:   g.parseTime(inc.Begin),
			}

			if inc.End != "" {
				resolvedAt := g.parseTime(inc.End)
				incident.ResolvedAt = &resolvedAt
			}

			result.Incidents = append(result.Incidents, incident)
		}
	}

	if hasIncidents {
		result.Status = models.StatusPartialOutage
	}

	return result, nil
}

func (g *GCPScraper) mapSeverity(severity string) models.OutageSeverity {
	switch severity {
	case "low":
		return models.SeverityMinor
	case "medium":
		return models.SeverityMajor
	case "high":
		return models.SeverityCritical
	default:
		return models.SeverityMinor
	}
}

func (g *GCPScraper) mapStatus(status string) models.OutageStatus {
	switch status {
	case "SERVICE_DISRUPTION":
		return models.StatusMajorOutage
	case "SERVICE_OUTAGE":
		return models.StatusMajorOutage
	case "SERVICE_INFORMATION":
		return models.StatusDegradedPerformance
	default:
		return models.StatusOperational
	}
}

func (g *GCPScraper) parseTime(timeStr string) time.Time {
	// Try RFC3339 first
	t, err := time.Parse(time.RFC3339, timeStr)
	if err == nil {
		return t
	}
	// Try alternate format
	t, err = time.Parse("2006-01-02T15:04:05", timeStr)
	if err != nil {
		return time.Now()
	}
	return t
}

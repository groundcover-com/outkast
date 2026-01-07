package stripe

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"time"

	"github.com/groundcovercom/outkast/internal/db/models"
	"github.com/groundcovercom/outkast/internal/scrapers"
)

type StripeScraper struct {
	scrapers.BaseScraper
	client *http.Client
}

type stripeStatusResponse struct {
	Page struct {
		ID        string `json:"id"`
		Name      string `json:"name"`
		UpdatedAt string `json:"updated_at"`
	} `json:"page"`
	Status struct {
		Indicator   string `json:"indicator"` // none, minor, major, critical
		Description string `json:"description"`
	} `json:"status"`
	Incidents []struct {
		ID              string `json:"id"`
		Name            string `json:"name"`
		Status          string `json:"status"`
		Impact          string `json:"impact"`
		ShortLink       string `json:"shortlink"`
		CreatedAt       string `json:"created_at"`
		UpdatedAt       string `json:"updated_at"`
		ResolvedAt      string `json:"resolved_at,omitempty"`
		MonitoringAt    string `json:"monitoring_at,omitempty"`
		IncidentUpdates []struct {
			Body      string `json:"body"`
			Status    string `json:"status"`
			CreatedAt string `json:"created_at"`
		} `json:"incident_updates"`
	} `json:"incidents"`
}

func init() {
	scraper := &StripeScraper{
		BaseScraper: scrapers.BaseScraper{
			VendorID: "stripe",
			Interval: 5 * time.Minute,
		},
		client: &http.Client{Timeout: 30 * time.Second},
	}
	scrapers.Register("stripe", scraper)
}

func (s *StripeScraper) Scrape(ctx context.Context) (*scrapers.ScraperResult, error) {
	req, err := http.NewRequestWithContext(ctx, "GET", "https://www.stripestatus.com/api/v2/status.json", nil)
	if err != nil {
		return nil, fmt.Errorf("failed to create request: %w", err)
	}

	resp, err := s.client.Do(req)
	if err != nil {
		return nil, fmt.Errorf("failed to fetch status: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("unexpected status code: %d", resp.StatusCode)
	}

	var data stripeStatusResponse
	if err := json.NewDecoder(resp.Body).Decode(&data); err != nil {
		return nil, fmt.Errorf("failed to decode response: %w", err)
	}

	result := &scrapers.ScraperResult{
		Status:      s.mapStatus(data.Status.Indicator),
		Incidents:   make([]scrapers.Incident, 0),
		LastChecked: time.Now(),
	}

	// Parse incidents
	for _, inc := range data.Incidents {
		if inc.Status != "resolved" {
			incident := scrapers.Incident{
				Title:       inc.Name,
				Description: s.getLatestUpdate(inc.IncidentUpdates),
				Severity:    s.mapSeverity(inc.Impact),
				Status:      s.mapIncidentStatus(inc.Status),
				StartedAt:   s.parseTime(inc.CreatedAt),
			}

			if inc.ResolvedAt != "" {
				resolvedAt := s.parseTime(inc.ResolvedAt)
				incident.ResolvedAt = &resolvedAt
			}

			result.Incidents = append(result.Incidents, incident)
		}
	}

	return result, nil
}

func (s *StripeScraper) mapStatus(indicator string) models.OutageStatus {
	switch indicator {
	case "none":
		return models.StatusOperational
	case "minor":
		return models.StatusDegradedPerformance
	case "major":
		return models.StatusPartialOutage
	case "critical":
		return models.StatusMajorOutage
	default:
		return models.StatusOperational
	}
}

func (s *StripeScraper) mapSeverity(impact string) models.OutageSeverity {
	switch impact {
	case "minor":
		return models.SeverityMinor
	case "major":
		return models.SeverityMajor
	case "critical":
		return models.SeverityCritical
	default:
		return models.SeverityMinor
	}
}

func (s *StripeScraper) mapIncidentStatus(status string) models.OutageStatus {
	switch status {
	case "investigating":
		return models.StatusMajorOutage
	case "identified":
		return models.StatusPartialOutage
	case "monitoring":
		return models.StatusDegradedPerformance
	case "resolved":
		return models.StatusOperational
	default:
		return models.StatusMajorOutage
	}
}

func (s *StripeScraper) getLatestUpdate(updates []struct {
	Body      string `json:"body"`
	Status    string `json:"status"`
	CreatedAt string `json:"created_at"`
}) string {
	if len(updates) > 0 {
		return updates[0].Body
	}
	return ""
}

func (s *StripeScraper) parseTime(timeStr string) time.Time {
	t, err := time.Parse(time.RFC3339, timeStr)
	if err != nil {
		return time.Now()
	}
	return t
}

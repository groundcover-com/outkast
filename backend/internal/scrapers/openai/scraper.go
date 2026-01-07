package openai

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"time"

	"github.com/groundcovercom/outkast/internal/db/models"
	"github.com/groundcovercom/outkast/internal/scrapers"
)

type OpenAIScraper struct {
	scrapers.BaseScraper
	client *http.Client
}

type openaiStatusResponse struct {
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
	scraper := &OpenAIScraper{
		BaseScraper: scrapers.BaseScraper{
			VendorID: "openai",
			Interval: 5 * time.Minute,
		},
		client: &http.Client{Timeout: 30 * time.Second},
	}
	scrapers.Register("openai", scraper)
}

func (o *OpenAIScraper) Scrape(ctx context.Context) (*scrapers.ScraperResult, error) {
	req, err := http.NewRequestWithContext(ctx, "GET", "https://status.openai.com/api/v2/summary.json", nil)
	if err != nil {
		return nil, fmt.Errorf("failed to create request: %w", err)
	}

	resp, err := o.client.Do(req)
	if err != nil {
		return nil, fmt.Errorf("failed to fetch status: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("unexpected status code: %d", resp.StatusCode)
	}

	var data openaiStatusResponse
	if err := json.NewDecoder(resp.Body).Decode(&data); err != nil {
		return nil, fmt.Errorf("failed to decode response: %w", err)
	}

	result := &scrapers.ScraperResult{
		Status:      o.mapStatus(data.Status.Indicator),
		Incidents:   make([]scrapers.Incident, 0),
		LastChecked: time.Now(),
	}

	for _, inc := range data.Incidents {
		if inc.Status != "resolved" {
			incident := scrapers.Incident{
				Title:       inc.Name,
				Description: o.getLatestUpdate(inc.IncidentUpdates),
				Severity:    o.mapSeverity(inc.Impact),
				Status:      o.mapIncidentStatus(inc.Status),
				StartedAt:   o.parseTime(inc.CreatedAt),
			}

			if inc.ResolvedAt != "" {
				resolvedAt := o.parseTime(inc.ResolvedAt)
				incident.ResolvedAt = &resolvedAt
			}

			result.Incidents = append(result.Incidents, incident)
		}
	}

	return result, nil
}

func (o *OpenAIScraper) mapStatus(indicator string) models.OutageStatus {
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

func (o *OpenAIScraper) mapSeverity(impact string) models.OutageSeverity {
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

func (o *OpenAIScraper) mapIncidentStatus(status string) models.OutageStatus {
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

func (o *OpenAIScraper) getLatestUpdate(updates []struct {
	Body      string `json:"body"`
	Status    string `json:"status"`
	CreatedAt string `json:"created_at"`
}) string {
	if len(updates) > 0 {
		return updates[0].Body
	}
	return ""
}

func (o *OpenAIScraper) parseTime(timeStr string) time.Time {
	t, err := time.Parse(time.RFC3339, timeStr)
	if err != nil {
		return time.Now()
	}
	return t
}

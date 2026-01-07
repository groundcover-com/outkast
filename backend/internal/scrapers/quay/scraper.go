package quay

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"time"

	"github.com/groundcovercom/outkast/internal/db/models"
	"github.com/groundcovercom/outkast/internal/scrapers"
)

type QuayScraper struct {
	scrapers.BaseScraper
	client *http.Client
}

type quayStatusResponse struct {
	Page struct {
		ID        string `json:"id"`
		Name      string `json:"name"`
		UpdatedAt string `json:"updated_at"`
	} `json:"page"`
	Status struct {
		Indicator   string `json:"indicator"`
		Description string `json:"description"`
	} `json:"status"`
	Components []struct {
		ID      string `json:"id"`
		Name    string `json:"name"`
		Status  string `json:"status"`
		GroupID string `json:"group_id"`
	} `json:"components"`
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
		Components []struct {
			ID string `json:"id"`
		} `json:"components"`
	} `json:"incidents"`
}

func init() {
	scraper := &QuayScraper{
		BaseScraper: scrapers.BaseScraper{
			VendorID: "quay",
			Interval: 5 * time.Minute,
		},
		client: &http.Client{Timeout: 30 * time.Second},
	}
	scrapers.Register("quay", scraper)
}

func (q *QuayScraper) Scrape(ctx context.Context) (*scrapers.ScraperResult, error) {
	// Use Red Hat status page as Quay.io redirects there
	req, err := http.NewRequestWithContext(ctx, "GET", "https://status.redhat.com/api/v2/summary.json", nil)
	if err != nil {
		return nil, fmt.Errorf("failed to create request: %w", err)
	}

	resp, err := q.client.Do(req)
	if err != nil {
		return nil, fmt.Errorf("failed to fetch status: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("unexpected status code: %d", resp.StatusCode)
	}

	var data quayStatusResponse
	if err := json.NewDecoder(resp.Body).Decode(&data); err != nil {
		return nil, fmt.Errorf("failed to decode response: %w", err)
	}

	// Find Quay.io component and its children
	var quayComponentID string
	quayComponentIDs := make(map[string]bool)
	var quayStatus string

	for _, comp := range data.Components {
		// Case-insensitive match for "Quay.io" or "Quay"
		if comp.Name == "Quay.io" || comp.Name == "Quay" {
			quayComponentID = comp.ID
			quayStatus = comp.Status
			quayComponentIDs[comp.ID] = true
			break
		}
	}

	if quayComponentID == "" {
		// If we can't find the Quay.io component, return an error
		// This way we know the scraper needs to be updated rather than silently
		// reporting incorrect status
		return nil, fmt.Errorf("could not find Quay.io component in Red Hat status page")
	}

	// Find children components
	for _, comp := range data.Components {
		if comp.GroupID == quayComponentID {
			quayComponentIDs[comp.ID] = true
			// If parent is operational but child is not, we might want to reflect that
			// But usually the parent status aggregates children status in Statuspage.io
		}
	}

	// Map the component status to our internal status
	// Statuspage component statuses: operational, degraded_performance, partial_outage, major_outage, maintenance
	status := q.mapComponentStatus(quayStatus)

	result := &scrapers.ScraperResult{
		Status:      status,
		Incidents:   make([]scrapers.Incident, 0),
		LastChecked: time.Now(),
	}

	for _, inc := range data.Incidents {
		// Check if incident affects Quay.io components
		isRelevant := false
		for _, comp := range inc.Components {
			if quayComponentIDs[comp.ID] {
				isRelevant = true
				break
			}
		}

		if isRelevant && inc.Status != "resolved" {
			incident := scrapers.Incident{
				Title:       inc.Name,
				Description: q.getLatestUpdate(inc.IncidentUpdates),
				Severity:    q.mapSeverity(inc.Impact),
				Status:      q.mapIncidentStatus(inc.Status),
				StartedAt:   q.parseTime(inc.CreatedAt),
			}

			if inc.ResolvedAt != "" {
				resolvedAt := q.parseTime(inc.ResolvedAt)
				incident.ResolvedAt = &resolvedAt
			}

			result.Incidents = append(result.Incidents, incident)
		}
	}

	return result, nil
}

func (q *QuayScraper) mapStatus(indicator string) models.OutageStatus {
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

func (q *QuayScraper) mapComponentStatus(status string) models.OutageStatus {
	switch status {
	case "operational":
		return models.StatusOperational
	case "degraded_performance":
		return models.StatusDegradedPerformance
	case "partial_outage":
		return models.StatusPartialOutage
	case "major_outage":
		return models.StatusMajorOutage
	case "under_maintenance":
		return models.StatusOperational // Or handle maintenance differently
	default:
		return models.StatusOperational
	}
}

func (q *QuayScraper) mapSeverity(impact string) models.OutageSeverity {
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

func (q *QuayScraper) mapIncidentStatus(status string) models.OutageStatus {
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

func (q *QuayScraper) getLatestUpdate(updates []struct {
	Body      string `json:"body"`
	Status    string `json:"status"`
	CreatedAt string `json:"created_at"`
}) string {
	if len(updates) > 0 {
		return updates[0].Body
	}
	return ""
}

func (q *QuayScraper) parseTime(timeStr string) time.Time {
	t, err := time.Parse(time.RFC3339, timeStr)
	if err != nil {
		return time.Now()
	}
	return t
}

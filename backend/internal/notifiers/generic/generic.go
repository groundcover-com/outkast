package generic

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"time"

	"github.com/groundcovercom/outkast/internal/db/models"
)

type GenericNotifier struct{}

func New() *GenericNotifier {
	return &GenericNotifier{}
}

func (g *GenericNotifier) GetType() models.NotifierType {
	return models.NotifierTypeGeneric
}

func (g *GenericNotifier) Send(ctx context.Context, notifier *models.Notifier, event *models.OutageEvent) error {
	payload := map[string]interface{}{
		"notifier_id":        notifier.ID,
		"vendor":             event.Vendor.Name,
		"vendor_id":          event.Vendor.ID,
		"vendor_slug":        event.Vendor.Slug,
		"vendor_status_page": event.Vendor.StatusPage,
		"outage_id":          event.Outage.ID,
		"title":              event.Outage.Title,
		"description":        event.Outage.Description,
		"severity":           event.Outage.Severity,
		"status":             event.Outage.Status,
		"started_at":         event.Outage.StartedAt,
		"resolved_at":        event.Outage.ResolvedAt,
		"is_resolved":        event.IsResolved,
		"timestamp":          time.Now().Unix(),
	}

	var buf bytes.Buffer
	if err := json.NewEncoder(&buf).Encode(payload); err != nil {
		return fmt.Errorf("failed to encode payload: %w", err)
	}

	req, err := http.NewRequestWithContext(ctx, "POST", notifier.URL, &buf)
	if err != nil {
		return fmt.Errorf("failed to create request: %w", err)
	}

	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("User-Agent", "Outkast-Notifier/1.0")

	client := &http.Client{
		Timeout: 30 * time.Second,
	}

	resp, err := client.Do(req)
	if err != nil {
		return fmt.Errorf("failed to send request: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return fmt.Errorf("webhook returned status code %d", resp.StatusCode)
	}

	return nil
}

func (g *GenericNotifier) Test(ctx context.Context, notifier *models.Notifier) error {
	// Create a realistic mock outage event
	now := time.Now()
	payload := map[string]interface{}{
		"type":               "test",
		"notifier_id":        notifier.ID,
		"vendor":             "Example Service",
		"vendor_id":          "test-vendor",
		"vendor_slug":        "example-service",
		"vendor_status_page": "https://status.example.com",
		"outage_id":          "test-outage-123",
		"title":              "🧪 Test Outage Notification",
		"description":        "This is a simulated outage notification to verify your webhook integration is working correctly. In a real scenario, this would contain details about the actual service disruption.",
		"severity":           string(models.SeverityMajor),
		"status":             string(models.StatusPartialOutage),
		"started_at":         now.Add(-15 * time.Minute).Format(time.RFC3339),
		"resolved_at":        nil,
		"is_resolved":        false,
		"timestamp":          now.Unix(),
		"message":            "Test notification sent successfully from Outkast",
	}

	var buf bytes.Buffer
	if err := json.NewEncoder(&buf).Encode(payload); err != nil {
		return fmt.Errorf("failed to encode test payload: %w", err)
	}

	req, err := http.NewRequestWithContext(ctx, "POST", notifier.URL, &buf)
	if err != nil {
		return fmt.Errorf("failed to create test request: %w", err)
	}

	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("User-Agent", "Outkast-Notifier/1.0")

	client := &http.Client{
		Timeout: 30 * time.Second,
	}

	resp, err := client.Do(req)
	if err != nil {
		return fmt.Errorf("failed to send test request: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return fmt.Errorf("test webhook returned status code %d", resp.StatusCode)
	}

	return nil
}

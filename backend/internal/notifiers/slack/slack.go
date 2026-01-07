package slack

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"time"

	"github.com/groundcovercom/outkast/internal/db/models"
)

type SlackNotifier struct{}

func New() *SlackNotifier {
	return &SlackNotifier{}
}

func (s *SlackNotifier) GetType() models.NotifierType {
	return models.NotifierTypeSlack
}

type slackMessage struct {
	Text        string            `json:"text,omitempty"`
	Blocks      []slackBlock      `json:"blocks,omitempty"`
	Attachments []slackAttachment `json:"attachments,omitempty"`
}

type slackBlock struct {
	Type     string           `json:"type"`
	Text     *slackTextBlock  `json:"text,omitempty"`
	Fields   []slackTextBlock `json:"fields,omitempty"`
	Elements []slackTextBlock `json:"elements,omitempty"`
}

type slackTextBlock struct {
	Type string `json:"type"`
	Text string `json:"text"`
}

type slackAttachment struct {
	Color  string `json:"color,omitempty"`
	Text   string `json:"text,omitempty"`
	Footer string `json:"footer,omitempty"`
}

func (s *SlackNotifier) Send(ctx context.Context, notifier *models.Notifier, event *models.OutageEvent) error {
	var emoji string

	if event.IsResolved {
		emoji = "✅"
	} else {
		switch event.Outage.Severity {
		case models.SeverityCritical:
			emoji = "🔴"
		case models.SeverityMajor:
			emoji = "🟡"
		default:
			emoji = "🟢"
		}
	}

	var statusText string
	if event.IsResolved {
		statusText = fmt.Sprintf("%s *%s - Incident Resolved*", emoji, event.Vendor.Name)
	} else {
		statusText = fmt.Sprintf("%s *%s - Service Disruption*", emoji, event.Vendor.Name)
	}

	payload := slackMessage{
		Text: statusText,
		Blocks: []slackBlock{
			{
				Type: "header",
				Text: &slackTextBlock{
					Type: "plain_text",
					Text: statusText,
				},
			},
			{
				Type: "section",
				Fields: []slackTextBlock{
					{
						Type: "mrkdwn",
						Text: fmt.Sprintf("*Title:*\n%s", event.Outage.Title),
					},
					{
						Type: "mrkdwn",
						Text: fmt.Sprintf("*Severity:*\n%s", event.Outage.Severity),
					},
					{
						Type: "mrkdwn",
						Text: fmt.Sprintf("*Status:*\n%s", event.Outage.Status),
					},
					{
						Type: "mrkdwn",
						Text: fmt.Sprintf("*Started:*\n%s", event.Outage.StartedAt.Format(time.RFC1123)),
					},
				},
			},
		},
	}

	if event.Outage.Description != "" {
		payload.Blocks = append(payload.Blocks, slackBlock{
			Type: "section",
			Text: &slackTextBlock{
				Type: "mrkdwn",
				Text: fmt.Sprintf("*Description:*\n%s", event.Outage.Description),
			},
		})
	}

	if event.IsResolved && event.Outage.ResolvedAt != nil {
		payload.Blocks = append(payload.Blocks, slackBlock{
			Type: "section",
			Text: &slackTextBlock{
				Type: "mrkdwn",
				Text: fmt.Sprintf("*Resolved:*\n%s", event.Outage.ResolvedAt.Format(time.RFC1123)),
			},
		})
	}

	// Add status page link if available
	if event.Vendor.StatusPage != "" {
		payload.Blocks = append(payload.Blocks, slackBlock{
			Type: "section",
			Text: &slackTextBlock{
				Type: "mrkdwn",
				Text: fmt.Sprintf("*Status Page:*\n<%s|%s>", event.Vendor.StatusPage, event.Vendor.StatusPage),
			},
		})
	}

	// Add notifier ID in footer
	payload.Blocks = append(payload.Blocks, slackBlock{
		Type: "context",
		Elements: []slackTextBlock{
			{
				Type: "mrkdwn",
				Text: fmt.Sprintf("Notifier ID: `%s`", notifier.ID),
			},
		},
	})

	var buf bytes.Buffer
	if err := json.NewEncoder(&buf).Encode(payload); err != nil {
		return fmt.Errorf("failed to encode payload: %w", err)
	}

	req, err := http.NewRequestWithContext(ctx, "POST", notifier.URL, &buf)
	if err != nil {
		return fmt.Errorf("failed to create request: %w", err)
	}

	req.Header.Set("Content-Type", "application/json")

	client := &http.Client{
		Timeout: 30 * time.Second,
	}

	resp, err := client.Do(req)
	if err != nil {
		return fmt.Errorf("failed to send request: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return fmt.Errorf("slack webhook returned status code %d", resp.StatusCode)
	}

	return nil
}

func (s *SlackNotifier) Test(ctx context.Context, notifier *models.Notifier) error {
	// Create a realistic mock outage event
	now := time.Now()
	mockEvent := &models.OutageEvent{
		Vendor: models.Vendor{
			ID:   "test-vendor",
			Name: "Example Service",
			Slug: "example-service",
		},
		Outage: models.Outage{
			ID:          "test-outage-123",
			Title:       "🧪 Test Outage Notification",
			Description: "This is a simulated outage notification to verify your Slack integration is working correctly. In a real scenario, this would contain details about the actual service disruption.",
			Severity:    models.SeverityMajor,
			Status:      models.StatusPartialOutage,
			StartedAt:   now.Add(-15 * time.Minute),
		},
		IsResolved: false,
	}

	emoji := "🟡"
	statusText := fmt.Sprintf("%s *%s - Service Disruption*", emoji, mockEvent.Vendor.Name)

	payload := slackMessage{
		Text: statusText,
		Blocks: []slackBlock{
			{
				Type: "header",
				Text: &slackTextBlock{
					Type: "plain_text",
					Text: statusText,
				},
			},
			{
				Type: "section",
				Fields: []slackTextBlock{
					{
						Type: "mrkdwn",
						Text: fmt.Sprintf("*Title:*\n%s", mockEvent.Outage.Title),
					},
					{
						Type: "mrkdwn",
						Text: fmt.Sprintf("*Severity:*\n%s", mockEvent.Outage.Severity),
					},
					{
						Type: "mrkdwn",
						Text: fmt.Sprintf("*Status:*\n%s", mockEvent.Outage.Status),
					},
					{
						Type: "mrkdwn",
						Text: fmt.Sprintf("*Started:*\n%s", mockEvent.Outage.StartedAt.Format(time.RFC1123)),
					},
				},
			},
			{
				Type: "section",
				Text: &slackTextBlock{
					Type: "mrkdwn",
					Text: fmt.Sprintf("*Description:*\n%s", mockEvent.Outage.Description),
				},
			},
			{
				Type: "section",
				Text: &slackTextBlock{
					Type: "mrkdwn",
					Text: "*Status Page:*\n<https://status.example.com|https://status.example.com>",
				},
			},
			{
				Type: "context",
				Elements: []slackTextBlock{
					{
						Type: "mrkdwn",
						Text: fmt.Sprintf("Notifier ID: `%s` | This is a test notification", notifier.ID),
					},
				},
			},
		},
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

	client := &http.Client{
		Timeout: 30 * time.Second,
	}

	resp, err := client.Do(req)
	if err != nil {
		return fmt.Errorf("failed to send test request: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return fmt.Errorf("test slack webhook returned status code %d", resp.StatusCode)
	}

	return nil
}

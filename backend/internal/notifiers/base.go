package notifiers

import (
	"context"

	"github.com/groundcovercom/outkast/internal/db/models"
)

// Notifier interface that all notification channels must implement
type Notifier interface {
	// GetType returns the notification type (slack, generic, etc.)
	GetType() models.NotifierType

	// Send sends a notification for the given outage event
	Send(ctx context.Context, notifier *models.Notifier, event *models.OutageEvent) error

	// Test tests the notifier configuration
	Test(ctx context.Context, notifier *models.Notifier) error
}

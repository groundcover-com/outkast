package models

import "time"

// Vendor represents a SaaS service provider
type Vendor struct {
	ID          string    `json:"id"`
	Name        string    `json:"name"`
	Slug        string    `json:"slug"`
	Description string    `json:"description"`
	Website     string    `json:"website"`
	StatusPage  string    `json:"status_page"`
	LogoURL     string    `json:"logo_url"`
	Category    string    `json:"category"`
	IsActive    bool      `json:"is_active"`
	CreatedAt   time.Time `json:"created_at"`
	UpdatedAt   time.Time `json:"updated_at"`
}

// NotifierType represents the type of notifier (slack, generic)
type NotifierType string

const (
	NotifierTypeSlack   NotifierType = "slack"
	NotifierTypeGeneric NotifierType = "generic"
)

// Notifier represents a notification destination
type Notifier struct {
	ID        string            `json:"id"`
	Name      string            `json:"name"`
	Owner     string            `json:"owner"`
	Type      NotifierType      `json:"type"`
	URL       string            `json:"url"`
	Config    map[string]string `json:"config"`
	VendorIDs []string          `json:"vendor_ids"`
	IsActive  bool              `json:"is_active"`
	CreatedAt time.Time         `json:"created_at"`
	UpdatedAt time.Time         `json:"updated_at"`
	LastNotificationSuccess *bool      `json:"last_notification_success,omitempty"`
	LastNotificationAt      *time.Time `json:"last_notification_at,omitempty"`
}

// OutageSeverity represents the severity of an outage
type OutageSeverity string

const (
	SeverityMinor    OutageSeverity = "minor"
	SeverityMajor    OutageSeverity = "major"
	SeverityCritical OutageSeverity = "critical"
)

// OutageStatus represents the current status
type OutageStatus string

const (
	StatusOperational         OutageStatus = "operational"
	StatusDegradedPerformance OutageStatus = "degraded_performance"
	StatusPartialOutage       OutageStatus = "partial_outage"
	StatusMajorOutage         OutageStatus = "major_outage"
)

// Outage represents a detected outage event
type Outage struct {
	ID          string         `json:"id"`
	VendorID    string         `json:"vendor_id"`
	Title       string         `json:"title"`
	Description string         `json:"description"`
	Severity    OutageSeverity `json:"severity"`
	Status      OutageStatus   `json:"status"`
	StartedAt   time.Time      `json:"started_at"`
	ResolvedAt  *time.Time     `json:"resolved_at,omitempty"`
	CreatedAt   time.Time      `json:"created_at"`
	UpdatedAt   time.Time      `json:"updated_at"`
}

// Notification represents a sent notification
type Notification struct {
	ID         string    `json:"id"`
	OutageID   string    `json:"outage_id"`
	NotifierID string    `json:"notifier_id"`
	Success    bool      `json:"success"`
	Error      string    `json:"error,omitempty"`
	SentAt     time.Time `json:"sent_at"`
}

// OutageEvent represents an outage event for notifications
type OutageEvent struct {
	Vendor     Vendor
	Outage     Outage
	IsResolved bool
}

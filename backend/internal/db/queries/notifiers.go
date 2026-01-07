package queries

import (
	"database/sql"
	"encoding/json"
	"fmt"

	"github.com/google/uuid"
	"github.com/groundcovercom/outkast/internal/db/models"
)

type NotifierQueries struct {
	db *sql.DB
}

func NewNotifierQueries(db *sql.DB) *NotifierQueries {
	return &NotifierQueries{db: db}
}

func (q *NotifierQueries) Create(notifier *models.Notifier) error {
	notifier.ID = uuid.New().String()

	configJSON, err := json.Marshal(notifier.Config)
	if err != nil {
		return fmt.Errorf("failed to marshal config: %w", err)
	}

	vendorIDsJSON, err := json.Marshal(notifier.VendorIDs)
	if err != nil {
		return fmt.Errorf("failed to marshal vendor_ids: %w", err)
	}

	query := `
		INSERT INTO notifiers (id, name, owner, type, url, config, vendor_ids, is_active, created_at, updated_at)
		VALUES (?, ?, ?, ?, ?, ?, ?, ?, datetime('now'), datetime('now'))
	`

	_, err = q.db.Exec(query, notifier.ID, notifier.Name, notifier.Owner, notifier.Type, notifier.URL, configJSON, vendorIDsJSON, notifier.IsActive)
	if err != nil {
		return fmt.Errorf("failed to create notifier: %w", err)
	}

	return nil
}

func (q *NotifierQueries) GetAll() ([]models.Notifier, error) {
	query := `
		SELECT 
			n.id, n.name, n.owner, n.type, n.url, n.config, n.vendor_ids, n.is_active, n.created_at, n.updated_at,
			last_notif.success, last_notif.sent_at
		FROM notifiers n
		LEFT JOIN (
			SELECT notifier_id, success, sent_at
			FROM notifications
			WHERE (notifier_id, sent_at) IN (
				SELECT notifier_id, MAX(sent_at)
				FROM notifications
				GROUP BY notifier_id
			)
		) last_notif ON n.id = last_notif.notifier_id
		ORDER BY n.created_at DESC
	`

	rows, err := q.db.Query(query)
	if err != nil {
		return nil, fmt.Errorf("failed to query notifiers: %w", err)
	}
	defer rows.Close()

	var notifiers []models.Notifier
	for rows.Next() {
		var n models.Notifier
		var configJSON, vendorIDsJSON []byte

		err := rows.Scan(
			&n.ID, &n.Name, &n.Owner, &n.Type, &n.URL, &configJSON, &vendorIDsJSON, &n.IsActive, &n.CreatedAt, &n.UpdatedAt,
			&n.LastNotificationSuccess, &n.LastNotificationAt,
		)
		if err != nil {
			return nil, fmt.Errorf("failed to scan notifier: %w", err)
		}

		if err := json.Unmarshal(configJSON, &n.Config); err != nil {
			n.Config = make(map[string]string)
		}

		if err := json.Unmarshal(vendorIDsJSON, &n.VendorIDs); err != nil {
			n.VendorIDs = []string{}
		}

		notifiers = append(notifiers, n)
	}

	return notifiers, nil
}

func (q *NotifierQueries) GetByID(id string) (*models.Notifier, error) {
	query := `
		SELECT id, name, owner, type, url, config, vendor_ids, is_active, created_at, updated_at
		FROM notifiers
		WHERE id = ?
	`

	var n models.Notifier
	var configJSON, vendorIDsJSON []byte

	err := q.db.QueryRow(query, id).Scan(&n.ID, &n.Name, &n.Owner, &n.Type, &n.URL, &configJSON, &vendorIDsJSON, &n.IsActive, &n.CreatedAt, &n.UpdatedAt)
	if err == sql.ErrNoRows {
		return nil, fmt.Errorf("notifier not found")
	}
	if err != nil {
		return nil, fmt.Errorf("failed to get notifier: %w", err)
	}

	if err := json.Unmarshal(configJSON, &n.Config); err != nil {
		n.Config = make(map[string]string)
	}

	if err := json.Unmarshal(vendorIDsJSON, &n.VendorIDs); err != nil {
		n.VendorIDs = []string{}
	}

	return &n, nil
}

func (q *NotifierQueries) GetByVendorID(vendorID string) ([]models.Notifier, error) {
	query := `
		SELECT id, name, owner, type, url, config, vendor_ids, is_active, created_at, updated_at
		FROM notifiers
		WHERE is_active = 1
	`

	rows, err := q.db.Query(query)
	if err != nil {
		return nil, fmt.Errorf("failed to query notifiers: %w", err)
	}
	defer rows.Close()

	var notifiers []models.Notifier
	for rows.Next() {
		var n models.Notifier
		var configJSON, vendorIDsJSON []byte

		err := rows.Scan(&n.ID, &n.Name, &n.Owner, &n.Type, &n.URL, &configJSON, &vendorIDsJSON, &n.IsActive, &n.CreatedAt, &n.UpdatedAt)
		if err != nil {
			return nil, fmt.Errorf("failed to scan notifier: %w", err)
		}

		if err := json.Unmarshal(configJSON, &n.Config); err != nil {
			n.Config = make(map[string]string)
		}

		if err := json.Unmarshal(vendorIDsJSON, &n.VendorIDs); err != nil {
			n.VendorIDs = []string{}
		}

		// Check if this notifier is subscribed to the vendor
		for _, vid := range n.VendorIDs {
			if vid == vendorID {
				notifiers = append(notifiers, n)
				break
			}
		}
	}

	return notifiers, nil
}

func (q *NotifierQueries) Delete(ids []string) error {
	if len(ids) == 0 {
		return nil
	}

	// Build placeholders for SQL IN clause
	placeholders := ""
	for i := range ids {
		if i > 0 {
			placeholders += ","
		}
		placeholders += "?"
	}

	query := fmt.Sprintf("DELETE FROM notifiers WHERE id IN (%s)", placeholders)

	args := make([]interface{}, len(ids))
	for i, id := range ids {
		args[i] = id
	}

	_, err := q.db.Exec(query, args...)
	if err != nil {
		return fmt.Errorf("failed to delete notifiers: %w", err)
	}

	return nil
}

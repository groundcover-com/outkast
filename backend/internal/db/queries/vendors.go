package queries

import (
	"database/sql"
	"fmt"

	"github.com/groundcovercom/outkast/internal/db/models"
)

type VendorQueries struct {
	db *sql.DB
}

func NewVendorQueries(db *sql.DB) *VendorQueries {
	return &VendorQueries{db: db}
}

func (q *VendorQueries) GetAll() ([]models.Vendor, error) {
	query := `
		SELECT id, name, slug, description, website, status_page, logo_url, category, is_active, created_at, updated_at
		FROM vendors
		WHERE is_active = true
		ORDER BY name ASC
	`

	rows, err := q.db.Query(query)
	if err != nil {
		return nil, fmt.Errorf("failed to query vendors: %w", err)
	}
	defer rows.Close()

	var vendors []models.Vendor
	for rows.Next() {
		var v models.Vendor
		err := rows.Scan(
			&v.ID, &v.Name, &v.Slug, &v.Description,
			&v.Website, &v.StatusPage, &v.LogoURL, &v.Category,
			&v.IsActive, &v.CreatedAt, &v.UpdatedAt,
		)
		if err != nil {
			return nil, fmt.Errorf("failed to scan vendor: %w", err)
		}
		vendors = append(vendors, v)
	}

	return vendors, nil
}

func (q *VendorQueries) GetByID(id string) (*models.Vendor, error) {
	query := `
		SELECT id, name, slug, description, website, status_page, logo_url, category, is_active, created_at, updated_at
		FROM vendors
		WHERE id = $1
	`

	var v models.Vendor
	err := q.db.QueryRow(query, id).Scan(
		&v.ID, &v.Name, &v.Slug, &v.Description,
		&v.Website, &v.StatusPage, &v.LogoURL, &v.Category,
		&v.IsActive, &v.CreatedAt, &v.UpdatedAt,
	)

	if err == sql.ErrNoRows {
		return nil, fmt.Errorf("vendor not found")
	}
	if err != nil {
		return nil, fmt.Errorf("failed to get vendor: %w", err)
	}

	return &v, nil
}

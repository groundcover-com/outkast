package handlers

import (
	"context"
	"log"
	"strings"
	"time"

	"github.com/gofiber/fiber/v2"
	"github.com/groundcovercom/outkast/internal/db/models"
	"github.com/groundcovercom/outkast/internal/db/queries"
	"github.com/groundcovercom/outkast/internal/notifiers"
)

type NotifierHandler struct {
	queries *queries.NotifierQueries
}

func NewNotifierHandler(queries *queries.NotifierQueries) *NotifierHandler {
	return &NotifierHandler{queries: queries}
}

type CreateNotifierRequest struct {
	Name      string              `json:"name"`
	Owner     string              `json:"owner"`
	Type      models.NotifierType `json:"type"`
	URL       string              `json:"url"`
	Config    map[string]string   `json:"config"`
	VendorIDs []string            `json:"vendor_ids"`
}

type DeleteNotifierRequest struct {
	IDs string `json:"ids"` // Comma-separated UUIDs
}

func (h *NotifierHandler) Create(c *fiber.Ctx) error {
	var req CreateNotifierRequest
	if err := c.BodyParser(&req); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"error": "Invalid request body",
		})
	}

	notifier := &models.Notifier{
		Name:      req.Name,
		Owner:     req.Owner,
		Type:      req.Type,
		URL:       req.URL,
		Config:    req.Config,
		VendorIDs: req.VendorIDs,
		IsActive:  true,
		CreatedAt: time.Now(),
		UpdatedAt: time.Now(),
	}

	if err := h.queries.Create(notifier); err != nil {
		log.Printf("Error creating notifier: %v\n", err)
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"error":   "Failed to create notifier",
			"details": err.Error(),
		})
	}

	return c.Status(fiber.StatusCreated).JSON(fiber.Map{
		"notifier": notifier,
		"message":  "Notifier created successfully. Save this ID: " + notifier.ID,
	})
}

func (h *NotifierHandler) GetAll(c *fiber.Ctx) error {
	notifiers, err := h.queries.GetAll()
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"error": "Failed to fetch notifiers",
		})
	}

	return c.JSON(fiber.Map{
		"notifiers": notifiers,
	})
}

func (h *NotifierHandler) Test(c *fiber.Ctx) error {
	notifierID := c.Params("id")

	notifier, err := h.queries.GetByID(notifierID)
	if err != nil {
		return c.Status(fiber.StatusNotFound).JSON(fiber.Map{
			"error": "Notifier not found",
		})
	}

	notifierImpl, err := notifiers.Get(notifier.Type)
	if err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"error": "Unsupported notifier type",
		})
	}

	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()

	if err := notifierImpl.Test(ctx, notifier); err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"error":   "Notifier test failed",
			"details": err.Error(),
		})
	}

	return c.JSON(fiber.Map{
		"message": "Notifier test successful",
	})
}

func (h *NotifierHandler) TestConfig(c *fiber.Ctx) error {
	var req CreateNotifierRequest
	if err := c.BodyParser(&req); err != nil {
		log.Printf("Error parsing test config request body: %v\n", err)
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"error": "Invalid request body",
		})
	}

	if req.URL == "" || req.Type == "" {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"error": "URL and type are required",
		})
	}

	notifierImpl, err := notifiers.Get(req.Type)
	if err != nil {
		log.Printf("Error getting notifier type '%s': %v\n", req.Type, err)
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"error": "Unsupported notifier type",
		})
	}

	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()

	// Create a temporary notifier for testing
	testNotifier := &models.Notifier{
		ID:     "test",
		Name:   req.Name,
		Type:   req.Type,
		URL:    req.URL,
		Config: req.Config,
	}

	log.Printf("Testing notifier: type=%s, url=%s\n", req.Type, req.URL)
	if err := notifierImpl.Test(ctx, testNotifier); err != nil {
		log.Printf("Notifier test failed: %v\n", err)
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"error":   "Notifier test failed",
			"details": err.Error(),
		})
	}

	log.Printf("Notifier test successful: type=%s\n", req.Type)
	return c.JSON(fiber.Map{
		"message": "Notifier test successful",
	})
}

func (h *NotifierHandler) Delete(c *fiber.Ctx) error {
	var req DeleteNotifierRequest
	if err := c.BodyParser(&req); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"error": "Invalid request body",
		})
	}

	// Parse comma-separated IDs
	idStr := strings.TrimSpace(req.IDs)
	if idStr == "" {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"error": "No IDs provided",
		})
	}

	ids := strings.Split(idStr, ",")
	for i := range ids {
		ids[i] = strings.TrimSpace(ids[i])
	}

	if err := h.queries.Delete(ids); err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"error": "Failed to delete notifiers",
		})
	}

	return c.JSON(fiber.Map{
		"message": "Notifiers deleted successfully",
		"count":   len(ids),
	})
}

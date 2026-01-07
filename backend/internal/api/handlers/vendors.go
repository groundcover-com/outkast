package handlers

import (
	"github.com/gofiber/fiber/v2"
	"github.com/groundcovercom/outkast/internal/db/queries"
)

type VendorHandler struct {
	queries *queries.VendorQueries
}

func NewVendorHandler(queries *queries.VendorQueries) *VendorHandler {
	return &VendorHandler{queries: queries}
}

func (h *VendorHandler) GetAll(c *fiber.Ctx) error {
	vendors, err := h.queries.GetAll()
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"error": "Failed to fetch vendors",
		})
	}

	return c.JSON(fiber.Map{
		"vendors": vendors,
	})
}

func (h *VendorHandler) GetByID(c *fiber.Ctx) error {
	id := c.Params("id")

	vendor, err := h.queries.GetByID(id)
	if err != nil {
		return c.Status(fiber.StatusNotFound).JSON(fiber.Map{
			"error": "Vendor not found",
		})
	}

	return c.JSON(fiber.Map{
		"vendor": vendor,
	})
}

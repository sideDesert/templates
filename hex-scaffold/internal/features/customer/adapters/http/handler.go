package http

import (
	"strconv"

	"hex-scaffold/internal/features/customer/core"

	"github.com/gofiber/fiber/v2"
)

// CustomerHandler handles HTTP requests for customer entities
type CustomerHandler struct {
	service *core.CustomerService
}

// NewCustomerHandler creates a new CustomerHandler
func NewCustomerHandler(service *core.CustomerService) *CustomerHandler {
	return &CustomerHandler{
		service: service,
	}
}

// Create creates a new Customer
func (h *customerHandler) Create(c *fiber.Ctx) error {
	var Customer core.customer
	if err := c.BodyParser(&customer); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"error": err.Error(),
		})
	}

	if err := h.service.Create(c.Context(), &Customer); err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"error": err.Error(),
		})
	}

	return c.Status(fiber.StatusCreated).JSON(customer)
}

// GetByID retrieves a customer by ID
func (h *customerHandler) GetByID(c *fiber.Ctx) error {
	id := c.Params("id")

	customer, err := h.service.GetByID(c.Context(), id)
	if err != nil {
		return c.Status(fiber.StatusNotFound).JSON(fiber.Map{
			"error": err.Error(),
		})
	}

	return c.JSON(customer)
}

// Update updates a customer
func (h *customerHandler) Update(c *fiber.Ctx) error {
	id := c.Params("id")

	var Customer core.customer
	if err := c.BodyParser(&Customer); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"error": err.Error(),
		})
	}

	customer.ID = id
	if err := h.service.Update(c.Context(), &customer); err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"error": err.Error(),
		})
	}

	return c.JSON(customer)
}

// Delete deletes a customer by ID
func (h *customerHandler) Delete(c *fiber.Ctx) error {
	id := c.Params("id")

	if err := h.service.Delete(c.Context(), id); err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"error": err.Error(),
		})
	}

	return c.Status(fiber.StatusNoContent).Send(nil)
}

// List retrieves all customer entities
func (h *CustomerHandler) List(c *fiber.Ctx) error {
	customerList, err := h.service.List(c.Context())
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"error": err.Error(),
		})
	}

	return c.JSON(customerList)
}%!(EXTRA string=customer, string=customer)
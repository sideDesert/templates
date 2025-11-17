package http

import (
	"github.com/gofiber/fiber/v2"
	"github.com/sideDesert/go-hex/internal/features/user/core"
)

type UserHandler struct {
	svc *core.UserService
}

func NewUserHandler(svc *core.UserService) *UserHandler {
	return &UserHandler{svc}
}

type RegisterUserRequest struct {
	Name  string `json:"name"`
	Email string `json:"email"`
}

func (h *UserHandler) Register(c *fiber.Ctx) error {
	var req RegisterUserRequest
	if err := c.BodyParser(&req); err != nil {
		return c.Status(400).JSON(fiber.Map{"error": "invalid request"})
	}

	user, err := h.svc.Register(req.Name, req.Email)
	if err != nil {
		return c.Status(500).JSON(fiber.Map{"error": err.Error()})
	}

	return c.JSON(fiber.Map{
		"id":    user.ID,
		"name":  user.Name,
		"email": user.Email,
	})
}

func (h *UserHandler) Health(c *fiber.Ctx) error {
	return c.JSON(fiber.Map{
		"status": "ok",
	})
}

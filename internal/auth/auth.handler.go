package auth

import "github.com/gofiber/fiber/v3"

type Handler struct {
	service *Service
}

func NewHandler(service *Service) *Handler {
	return &Handler{service: service}
}

func (h *Handler) Register(c fiber.Ctx) error {
	var body struct {
		Name     string
		Email    string
		Password string
	}
	if err := c.Bind().Body(&body); err != nil {
		return c.Status(500).JSON(fiber.Map{"error": "invalid body"})
	}
	if err := h.service.Register(body.Name, body.Email, body.Password); err != nil {
		return c.Status(400).JSON(fiber.Map{"error": err.Error()})
	}
	return c.JSON(fiber.Map{"message": "registered"})
}

func (h *Handler) Login(c fiber.Ctx) error {
	var body struct {
		Email    string
		Password string
	}

	if err := c.Bind().Body(&body); err != nil {
		return c.Status(400).JSON(fiber.Map{"error": "invalid body"})
	}
	access, refresh, err := h.service.Login(body.Email, body.Password)
	if err != nil {
		return c.Status(400).JSON(fiber.Map{"error": err.Error()})
	}
	c.Cookie(&fiber.Cookie{
		Name:     "access_token",
		Value:    access,
		HTTPOnly: true,
		Secure:   false,
	})

	c.Cookie(&fiber.Cookie{
		Name:     "refresh_token",
		Value:    refresh,
		HTTPOnly: true,
		Secure:   false,
	})

	return c.JSON(fiber.Map{"message": "login success"})

}

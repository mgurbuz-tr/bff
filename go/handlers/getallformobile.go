package handler

import (
	"github.com/gofiber/fiber/v2"
	"github.com/mgurbuz-tr/bff/internal/service"
)

func GetAllMobileHandler(svc *service.GetAllMobileService) fiber.Handler {
	return func(c *fiber.Ctx) error {
		data, err := svc.Fetch()
		if err != nil {
			return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
				"error": err.Error(),
			})
		}
		return c.JSON(data)
	}
}

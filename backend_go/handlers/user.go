package handlers

import (
	"net/http"
	"strconv"
	"log"

	"backend_go/services"

	"github.com/gofiber/fiber/v2"
)

type UserHandler struct {
	userService services.UserService
}

func NewUserHandler(userService services.UserService) *UserHandler {
	return &UserHandler{
		userService: userService,
	}
}

func (h *UserHandler) HandleGetTopUsers(c *fiber.Ctx) error {
	users, err := h.userService.GetTopUsers()
	if err != nil {
		return err
	}
	return c.JSON(users)
}

func (h *UserHandler) HandleGetSuggestedUsers(c *fiber.Ctx) error {
	userID, ok := c.Locals("userID").(uint)
	if !ok {
		return c.Status(fiber.StatusUnauthorized).JSON(fiber.Map{
			"error": "Unauthorized",
		})
	}
	limit, err := strconv.Atoi(c.Query("limit", "10"))
	if err != nil || limit <= 0 {
		limit = 10
	}
	suggestedUsers, err := h.userService.GetSuggestedUsers(userID, limit)
	if err != nil {
		log.Printf("Internal Server Error: %v", err)
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"error": "Internal server error",
		})
	}
	return c.Status(http.StatusOK).JSON(suggestedUsers)
}
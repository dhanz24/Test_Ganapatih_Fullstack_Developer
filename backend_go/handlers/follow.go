package handlers

import (
	"net/http"
	"strconv"
	"errors"
	"log"
	"fmt"

	"backend_go/services"

	"github.com/gofiber/fiber/v2"
)

type FollowHandler struct {
	followService services.FollowService
}

func NewFollowHandler(followService services.FollowService) *FollowHandler {
	return &FollowHandler{
		followService: followService,
	}
}

func (h* FollowHandler) HandleFollowUser(c *fiber.Ctx) error {
	followerID, ok := c.Locals("userID").(uint)
	if !ok {
		return c.Status(fiber.StatusUnauthorized).JSON(fiber.Map{"error": "Unauthorized"})
	}

	followeeIDParam := c.Params("id")
	followeeID, err := strconv.ParseUint(followeeIDParam, 10, 32)
	if err != nil {
		return c.Status(http.StatusBadRequest).JSON(fiber.Map{
			"error": "Invalid followee ID",
		})
	}
	err = h.followService.FollowUser(followerID, uint(followeeID))
	if err != nil {
		return h.mapErrorToStatus(c, err)
	}
	return c.Status(http.StatusOK).JSON(fiber.Map{
		"message": fmt.Sprintf("you are now following user %d", followeeID),
	})
}

func (h* FollowHandler) HandleUnfollowUser(c *fiber.Ctx) error {
	followerID, ok := c.Locals("userID").(uint)
	if !ok {
		return c.Status(fiber.StatusUnauthorized).JSON(fiber.Map{"error": "Unauthorized"})
	}
	followeeIDParam := c.Params("id")
	followeeID, err := strconv.ParseUint(followeeIDParam, 10, 32)
	if err != nil {
		return c.Status(http.StatusBadRequest).JSON(fiber.Map{
			"error": "Invalid followee ID",
		})
	}
	err = h.followService.UnfollowUser(followerID, uint(followeeID))
	if err != nil {
		return h.mapErrorToStatus(c, err)
	}
	return c.Status(http.StatusOK).JSON(fiber.Map{
		"message": fmt.Sprintf("you are unfollowing user %d", followeeID),
	})
	}



func (h *FollowHandler) mapErrorToStatus(c *fiber.Ctx, err error) error {
	switch {
	case errors.Is(err, services.ErrUserNotFound):
		return c.Status(http.StatusNotFound).JSON(fiber.Map{"error": "User not found"})

	case errors.Is(err, services.ErrAlreadyFollowing):
		return c.Status(http.StatusBadRequest).JSON(fiber.Map{"error": "You are already following this user"})

	case errors.Is(err, services.ErrNotFollowing):
		return c.Status(http.StatusBadRequest).JSON(fiber.Map{"error": "You are not following this user"})

	case errors.Is(err, services.ErrCannotFollowSelf):
		return c.Status(http.StatusBadRequest).JSON(fiber.Map{"error": "You cannot follow yourself"})

	default:
		// 500 Internal Server Error untuk error lainnya
		log.Printf("Internal Server Error: %v", err)
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": "Internal server error"})
	}
}
package handlers

import (
	"net/http"
	"strconv"
	"errors"
	"time"
	"log"

	"backend_go/services"

	"github.com/gofiber/fiber/v2"
)

type PostResponseItem struct {
	ID        uint      `json:"id"`
	UserID    uint      `json:"userid"`
	Content   string    `json:"content"`
	CreatedAt time.Time `json:"createdat"`
}

type PostHandler struct {
	postService services.PostService
}

func NewPostHandler(postService services.PostService) *PostHandler{
	return &PostHandler {
		postService: postService,
	}
}

func (h *PostHandler) HandleCreatePost(c *fiber.Ctx) error {
	userID, ok := c.Locals("userID").(uint)
	if !ok {
		return c.Status(fiber.StatusUnauthorized).JSON(fiber.Map{
			"error": "Unauthorized",
		})
	}

	var body struct {
		Content string `json:"content"`
	}
	if err := c.BodyParser(&body); err != nil {
		return c.Status(http.StatusBadRequest).JSON(fiber.Map{
			"error": "Invalid request body",
		})
	}

	post, err := h.postService.CreatePost(userID, body.Content)
	if err != nil {
		return h.mapErrorToStatus(c, err)
	}

	return c.Status(http.StatusCreated).JSON(PostResponseItem{
		ID:        post.ID,
		UserID:    post.UserID,
		Content:   post.Content,
		CreatedAt: post.CreatedAt,
	})
}

func (h *PostHandler) HandleGetFeeds(c *fiber.Ctx) error {
	userID, ok := c.Locals("userID").(uint)
	if !ok {
		return c.Status(fiber.StatusUnauthorized).JSON(fiber.Map{
			"error": "Unauthorized",
		})
	}

	page, err := strconv.Atoi(c.Query("page", "1"))
	if err != nil || page <= 0 {
		page = 1
	}
	limit, err := strconv.Atoi(c.Query("limit", "10"))
	if err != nil || limit <= 0 {
		limit = 10
	}

	feed, err := h.postService.GetFeeds(userID, page, limit)
	if err != nil {
		return h.mapErrorToStatus(c, err)
	}

	return c.Status(http.StatusOK).JSON(feed)
}

func (h *PostHandler) mapErrorToStatus(c *fiber.Ctx, err error) error {
	switch {
	case errors.Is(err, services.ErrPostIsEmpty):
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"error": "post content cannot be empty",
		})

	case errors.Is(err, services.ErrPostTooLong):
		return c.Status(http.StatusUnprocessableEntity).JSON(fiber.Map{
			"error": "post content exceeds 200 characters",
		})

	case errors.Is(err, services.ErrFeedNotFound):
		return c.Status(http.StatusNotFound).JSON(fiber.Map{
			"error": "no posts found for your feed",
		})

	default:
		log.Printf("Internal Server Error: %v", err)
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"error": "Internal server error",
		})
	}
}
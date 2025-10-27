package handlers

import (
	"errors"
	"time"
	"log"

	"backend_go/services"

	"github.com/gofiber/fiber/v2"
)

type AuthHandler struct {
	authService services.AuthService
}

func NewAuthHandler(authService services.AuthService) *AuthHandler {
	return &AuthHandler{
		authService: authService,
	}
}

type registerLoginRequest struct {
	Username string `json:"username"`
	Password string `json:"password"`
}

type registerResponse struct {
	ID       uint   `json:"id"`
	Username string `json:"username"`
}

type loginResponse struct {
	Token string `json:"token"`
}

type refreshResponse struct {
	AccessToken string `json:"accessToken"`
}

func (h *AuthHandler) Register(c *fiber.Ctx) error {
	var req registerLoginRequest

	// parse json
	if err := c.BodyParser(&req); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"error": "Cannot parse JSON",
		})
	}

	user, err := h.authService.Register(req.Username, req.Password)
	if err != nil {
		return h.mapErrorToStatus(c, err)
	}

	// login success
	return c.Status(fiber.StatusCreated).JSON(registerResponse{
		ID:       user.ID,
		Username: user.Username,
	})
}

func (h *AuthHandler) Login(c *fiber.Ctx) error {
	var req registerLoginRequest

	if err := c.BodyParser(&req); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"error": "Cannot parse JSON",
		})
	}

	accessToken, refreshToken, err := h.authService.Login(req.Username, req.Password)
	if err != nil {
		return h.mapErrorToStatus(c, err)
	}

	// set refresh token in http-only cookie
	c.Cookie(&fiber.Cookie{
		Name:     "refresh_token",
		Value:    refreshToken,
		Expires:  time.Now().Add(time.Hour * 24 * 7), // 7 hari
		HTTPOnly: true,
		Secure:   true,
	})

	// return access token in res body
	return c.Status(fiber.StatusOK).JSON(loginResponse{
		Token: accessToken,
	})
}

func (h *AuthHandler) RefreshToken(c *fiber.Ctx) error {
	// get refresh token from cookie
	refreshToken := c.Cookies("refresh_token")
	if refreshToken == "" {
		return c.Status(fiber.StatusUnauthorized).JSON(fiber.Map{
			"error": "Missing refresh token cookie",
		})
	}

	newAccessToken, err := h.authService.RefreshToken(refreshToken)
	if err != nil {
		return h.mapErrorToStatus(c, err)
	}

	// return new access token
	return c.Status(fiber.StatusOK).JSON(refreshResponse{
		AccessToken: newAccessToken,
	})
}

func (h *AuthHandler) Logout(c *fiber.Ctx) error {
	// get refresh token from cookie
	refreshToken := c.Cookies("refresh_token")
	if refreshToken == "" {
		// if no refresh token, nothing to do
		return c.SendStatus(fiber.StatusNoContent)
	}

	if err := h.authService.Logout(refreshToken); err != nil {
		log.Printf("Error logging out (session not found/db error): %v", err)
	}

	// delete cookie
	c.Cookie(&fiber.Cookie{
		Name:     "refresh_token",
		Value:    "",
		Expires:  time.Now().Add(-time.Hour), // Set to past time to delete
		HTTPOnly: true,
		Secure:   true,
	})

	return c.Status(fiber.StatusOK).JSON(fiber.Map{
		"message": "Logged out successfully",
	})
}


// --- Helper ---

func (h *AuthHandler) mapErrorToStatus(c *fiber.Ctx, err error) error {
	switch {
	case errors.Is(err, services.ErrUserExists):
		// 409 Conflict
		return c.Status(fiber.StatusConflict).JSON(fiber.Map{"error": err.Error()})

	case errors.Is(err, services.ErrInvalidCredentials):
		// 401 Unauthorized
		return c.Status(fiber.StatusUnauthorized).JSON(fiber.Map{"error": err.Error()})

	case errors.Is(err, services.ErrValidation):
		// 422 Unprocessable Entity
		return c.Status(fiber.StatusUnprocessableEntity).JSON(fiber.Map{"error": err.Error()})

	case errors.Is(err, services.ErrTokenInvalid),
		errors.Is(err, services.ErrTokenExpired),
		errors.Is(err, services.ErrSessionNotFound):
		// 401 Unauthorized
		return c.Status(fiber.StatusUnauthorized).JSON(fiber.Map{"error": err.Error()})

	default:
		// 500 Internal Server Error untuk error lainnya
		log.Printf("Internal Server Error: %v", err)
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": "Internal server error"})
	}
}


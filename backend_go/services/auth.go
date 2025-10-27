package services

import (
	"crypto/rand"
	"encoding/base64"
	"strings"
	"errors"
	"time"
	"log"
	
	"backend_go/config"
	"backend_go/models"

	"github.com/golang-jwt/jwt/v5"
	"golang.org/x/crypto/bcrypt"
	"gorm.io/gorm"
)

// Error definitions
var (
	ErrValidation       = errors.New("validation failed usernames and passwords must be at least 5 characters long")
	ErrUserExists       = errors.New("username already taken")
	ErrInvalidCredentials = errors.New("invalid credentials")
	ErrTokenInvalid     = errors.New("token is invalid")
	ErrTokenExpired     = errors.New("token is expired")
	ErrSessionNotFound  = errors.New("session not found")
)

const (
	minCredLen         = 5
	accessTokenExpiry  = time.Minute * 15      // Access token singkat
	refreshTokenExpiry = time.Hour * 24 * 7  // Refresh token panjang (7 hari)
	refreshTokenLength = 32              
)

type AuthService interface {
	Register(username, password string) (*models.User, error)
	Login(username, password string) (accessToken, refreshToken string, err error)
	RefreshToken(refreshToken string) (newAccessToken string, err error)
	Logout(userID string) error
}
type authService struct {
	// koneksi database yang di-inject
	db *gorm.DB
}

func NewAuthService(db *gorm.DB) AuthService {
	return &authService{db: db}
}

func (s *authService) Register(username, password string) (*models.User, error) {
	username = strings.TrimSpace(username)
	password = strings.TrimSpace(password)

	if len(username) < minCredLen || len(password) < minCredLen {
		return nil, ErrValidation
	}

	//check existing user
	var existingUser models.User
	if err := s.db.Where("username = ?", username).First(&existingUser).Error; err == nil {
		return nil, ErrUserExists 
	}

	//hash password
	hashedPassword, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
	if err != nil {
		return nil, err
	}

	//create user
	newUser := models.User{
		Username:  username,
		Password:  string(hashedPassword),
	}

	//save to db
	if err := s.db.Create(&newUser).Error; err != nil {
		return nil, err
	}

	return &newUser, nil
}

func (s *authService) Login(username, password string) (string, string, error) {
	username = strings.TrimSpace(username)
	password = strings.TrimSpace(password)

	if len(username) < minCredLen || len(password) < minCredLen {
		return "", "", ErrValidation
	}

	//find user from model by username
	var user models.User
	if err := s.db.Where("username = ?", username).First(&user).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return "", "", ErrInvalidCredentials
		}
		return "", "", err
	}

	//check password
	if err := bcrypt.CompareHashAndPassword([]byte(user.Password), []byte(password)); err != nil {
		return "", "", ErrInvalidCredentials
	}

	//create access token
	accessToken, err := s.generateAccessToken(user.ID)
	if err != nil {
		return "", "", err
	}

	//create refresh token
	refreshToken, err := s.generateRefreshToken(user.ID)
	if err != nil {
		return "", "", err
	}

	return accessToken, refreshToken, nil
}


func (s *authService) RefreshToken(refreshToken string) (string, error) {
	if refreshToken == "" {
		return "", ErrTokenInvalid
	}

	var session models.UserSession
	if err := s.db.Where("refresh_token = ?", refreshToken).First(&session).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return "", ErrSessionNotFound
		}
		return "", err
	}

	// check if session expired
	if time.Now().After(session.ExpiresAt) {
		s.db.Delete(&session)
		return "", ErrTokenExpired
	}

	// generate new access token
	newAccessToken, err := s.generateAccessToken(session.UserID)
	if err != nil {
		return "", err
	}

	return newAccessToken, nil
}

// logout and delete session
func (s *authService) Logout(refreshToken string) error {
	if refreshToken == "" {
		return ErrTokenInvalid
	}

	// delete session from refresh token
	result := s.db.Where("refresh_token = ?", refreshToken).Delete(&models.UserSession{})
	if result.Error != nil {
		return result.Error
	}
	if result.RowsAffected == 0 {
		return ErrSessionNotFound
	}
	return nil
}

// --- Helper Functions ---

func (s *authService) generateAccessToken(userID uint) (string, error) {
	jwtSecret := string(config.JwtSecret)
	if jwtSecret == "" {
		return "", errors.New("JWT_SECRET environment variable not set")
	}

	claims := jwt.MapClaims{
		"user_id": userID,
		"exp": time.Now().Add(accessTokenExpiry).Unix(),
		"iat": time.Now().Unix(),
		"typ": "access",
	}

	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	return token.SignedString([]byte(jwtSecret))
}

// generateRefreshToken
func (s *authService) generateRefreshToken(userID uint) (string, error) {
	//generate random token
	tokenBytes := make([]byte, refreshTokenLength)
	if _, err := rand.Read(tokenBytes); err != nil {
		return "", err
	}
	tokenString := base64.URLEncoding.EncodeToString(tokenBytes)

	expiresAt := time.Now().Add(refreshTokenExpiry)

	//create session
	session := models.UserSession{ 
		UserID:       userID,
		RefreshToken: tokenString,
		ExpiresAt:    expiresAt,
	}

	// delete old sessions
	if err := s.db.Where("user_id = ?", userID).Delete(&models.UserSession{}).Error; err != nil {
		log.Printf("Warning: Failed to clear old sessions for user %d: %v", userID, err)
	}

	//save session to db
	if err := s.db.Create(&session).Error; err != nil { 
		return "", err
	}

	return tokenString, nil
}



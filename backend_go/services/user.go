package services

import (
	"errors"
	"strings"

	"backend_go/models"

	"gorm.io/gorm"
	"golang.org/x/crypto/bcrypt"
)

type TopUserResponse struct {
	UserID    uint   `json:"user_id"`
	Username  string `json:"username"`
	PostCount int    `json:"post_count"`
}

type SuggestedUserResponse struct {
	ID         uint   `json:"id"`
	Username   string `json:"username"`
	IsFollowed bool   `json:"is_followed"`
}

type userService struct {
	db *gorm.DB
}

type UserService interface {
	GetByID(userID uint) (*models.User, error)
	GetAllUsers() ([]models.User, error)
	UpdateUser(userID uint,username, password string) (*models.User, error)
	DeleteUser(userID uint) error
	GetTopUsers() ([]TopUserResponse, error) 
	GetSuggestedUsers(userID uint, limit int) ([]SuggestedUserResponse, error)
}

func NewUserService(db *gorm.DB) UserService {
	return &userService{db: db}
}

func (s *userService) GetByID(userID uint) (*models.User, error) {
	var user models.User
	if err := s.db.First(&user, userID).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, ErrUserNotFound
		}
		return nil, err
	}
	return &user, nil
}

func (s *userService) GetAllUsers() ([]models.User, error) {
	var users []models.User
	if err := s.db.Find(&users).Error; err != nil {
		return nil, err
	}
	return users, nil
}

func (s *userService) UpdateUser(userID uint, newUsername, newPassword string) (*models.User, error) {
	newUsername = strings.TrimSpace(newUsername)
	newPassword = strings.TrimSpace(newPassword)

	if len(newUsername) < minCredLen || len(newPassword) < minCredLen {
		return nil, ErrValidation
	}

	var user models.User
	if err := s.db.First(&user, userID).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, ErrUserNotFound
		}
		return nil, err
	}

	var existingUser models.User
	if err := s.db.Where("username = ? AND id != ?", newUsername, userID).First(&existingUser).Error; err == nil {
		return nil, ErrUserExists
	}

	hashedPassword, err := bcrypt.GenerateFromPassword([]byte(newPassword), bcrypt.DefaultCost)
	if err != nil {
		return nil, err
	}

	user.Username = newUsername
	user.Password = string(hashedPassword)

	if err := s.db.Save(&user).Error; err != nil {
		return nil, err
	}

	return &user, nil
}

func (s *userService) DeleteUser(userID uint) error {
	if err := s.db.Delete(&models.User{}, userID).Error; err != nil {
		return err
	}
	return nil
}

// GetTopUsers mengembalikan 10 user teratas berdasarkan jumlah post
func (s *userService) GetTopUsers() ([]TopUserResponse, error) {
	var results []TopUserResponse

	// menghitung post per user, mengurutkan, dan mengambil 5 teratas.
	err := s.db.Table("users u").
		Select("u.id as user_id, u.username, COUNT(p.id) as post_count").
		Joins("JOIN posts p ON u.id = p.user_id").
		Group("u.id, u.username").
		Order("post_count DESC").
		Limit(5).
		Find(&results).Error

	if err != nil {
		return nil, err
	}

	return results, nil
}

// GetSuggestedUsers return user not followed yet
func (s *userService) GetSuggestedUsers(userID uint, limit int) ([]SuggestedUserResponse, error) {
	if limit <= 0 {
		limit = 10
	}

	var suggestedUsers []SuggestedUserResponse

	err := s.db.
		Table("users u").
		Select(`u.id,
		        u.username,
		        CASE WHEN f.follower_id IS NOT NULL THEN TRUE ELSE FALSE END AS is_followed`).
		Joins("LEFT JOIN follows f ON f.follower_id = ? AND f.followee_id = u.id", userID).
		Where("u.id != ?", userID).
		Limit(limit).
		Scan(&suggestedUsers).Error

	if err != nil {
		return nil, err
	}

	return suggestedUsers, nil
}
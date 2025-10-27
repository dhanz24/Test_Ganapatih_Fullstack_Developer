package services

import (
	"errors"
	"strings"

	"backend_go/models"

	"gorm.io/gorm"
)

var (
	ErrUserNotFound     = errors.New("user not found")
	ErrAlreadyFollowing = errors.New("you are already following this user")
	ErrNotFollowing     = errors.New("you are not following this user")
	ErrCannotFollowSelf = errors.New("user cannot follow themselves")
)

type FollowService interface {
	FollowUser(followerID, followeeID uint) error
	UnfollowUser(followerID, followeeID uint) error
}

type followService struct {
	db *gorm.DB
}

func NewFollowService(db *gorm.DB) FollowService {
	return &followService{db: db}
}

func (s *followService) FollowUser(followerID, followeeID uint) error {
	if followerID == followeeID {
		return ErrCannotFollowSelf
	}

	// using transaction to ensure data integrity
	tx := s.db.Begin()
	defer func() {
		if r := recover(); r != nil {
			tx.Rollback()
		}
	}()
	
	var user models.User
	if err := tx.First(&user, followeeID).Error; err != nil {
		tx.Rollback()
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return ErrUserNotFound
		}
		return err
	}

	follow := models.Follow{
		FollowerID: followerID,
		FolloweeID: followeeID,
	}

	if err := tx.Create(&follow).Error; err != nil {
		tx.Rollback()
		// if error is duplicate key, so user is already following
		if strings.Contains(err.Error(), "duplicate key") || strings.Contains(err.Error(), "UniqueConstraint") {
			return ErrAlreadyFollowing
		}
		return err
	}

	// commit transaction
	return tx.Commit().Error
}

func (s *followService) UnfollowUser(followerID, followeeID uint) error {
	// Cek user
	var user models.User
	if err := s.db.First(&user, followeeID).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return ErrUserNotFound
		}
		return err
	}

	follow := models.Follow{
		FollowerID: followerID,
		FolloweeID: followeeID,
	}

	result := s.db.Delete(&follow)
	
	if result.Error != nil {
		return result.Error
	}

	if result.RowsAffected == 0 {
		return ErrNotFollowing
	}

	return nil
}
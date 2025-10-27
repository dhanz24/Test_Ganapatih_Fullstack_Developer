package services

import (
	"time"
	"errors"
	"strings"

	"backend_go/models"

	"gorm.io/gorm"
)

var (
	ErrPostTooLong  = errors.New("post content exceeds 200 characters")
	ErrPostIsEmpty  = errors.New("post content cannot be empty")
	ErrFeedNotFound = errors.New("no posts found for your feed")	
)

type FeedItem struct {
	ID        uint      `json:"id"`
	UserID    uint      `json:"userid"`
	Username  string    `json:"username"`
	Content   string    `json:"content"`
	CreatedAt time.Time `json:"createdat"`
}

type FeedsResponse struct {
	Page  int                `json:"page"`
	Posts []FeedItem `json:"posts"`
}

type PostService interface {
	CreatePost(userID uint, content string) (*models.Post, error)
	GetFeeds(userID uint, page, limit int) (*FeedsResponse, error)
}

type postService struct {
	db *gorm.DB
}

func NewPostService(db *gorm.DB) PostService {
	return &postService{db: db}
}

func (s *postService) CreatePost(userID uint, content string) (*models.Post, error) {
	content = strings.TrimSpace(content)

	if content == "" {
		return nil, ErrPostIsEmpty
	}
	if len(content) > 200 {
		return nil, ErrPostTooLong
	}

	post := &models.Post{
		UserID:  userID,
		Content: content,
	}

	if err := s.db.Create(post).Error; err != nil {
		return nil, err
	}

	return post, nil
}

func (s *postService) GetFeeds(userID uint, page, limit int) (*FeedsResponse, error) {
	if page <= 0 {
		page = 1
	}
	if limit <= 0 {
		limit = 10
	}
	offset := (page - 1) * limit

	var feedItems []FeedItem

	// subquery for following users
	subQuery := s.db.Model(&models.Follow{}).
		Select("followee_id").
		Where("follower_id = ?", userID)

	// Menggunakan Table() dan Joins() untuk menggabungkan posts dan users
	// Menggunakan Select() untuk memetakan hasil ke struct FeedItem
	err := s.db.Table("posts p").
		Select("p.id, p.user_id, u.username, p.content, p.created_at").
		Joins("JOIN users u ON p.user_id = u.id").
		Where("(p.user_id IN (?) OR p.user_id = ?)", subQuery, userID).
		Order("p.created_at DESC").
		Limit(limit).
		Offset(offset).
		Find(&feedItems).Error


	if err != nil {
		return nil, err
	}

	// 5. Buat respons akhir
	feedResponse := &FeedsResponse{
		Page:  page,
		Posts: feedItems,
	}

	return feedResponse, nil
}



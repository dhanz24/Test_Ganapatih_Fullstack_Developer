package models

import "time"

type Post struct {
    ID        uint      `gorm:"primaryKey" json:"id"`
    UserID    uint      `json:"user_id"`
    Content   string    `gorm:"size:200" json:"content"`
    CreatedAt time.Time `json:"created_at"`
}
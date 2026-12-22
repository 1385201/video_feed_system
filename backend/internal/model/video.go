package model

import "time"

type Video struct {
	ID           int64     `gorm:"primaryKey;autoIncrement" json:"id"`
	AuthorID     int64     `gorm:"not null;index" json:"author_id"`
	Title        string    `gorm:"not null;type:varchar(64)" json:"title"`
	Description  string    `gorm:"type:varchar(255);not null;default:''" json:"description"`
	VideoURL     string    `gorm:"not null;type:varchar(255)" json:"video_url"`
	CoverURL     string    `gorm:"not null;type:varchar(255)" json:"cover_url"`
	LikeCount    int64     `gorm:"not null;default:0" json:"like_count"`
	CommentCount int64     `gorm:"not null;default:0" json:"comment_count"`
	CreatedAt    time.Time `json:"created_at"`
	UpdatedAt    time.Time `json:"updated_at"`
}

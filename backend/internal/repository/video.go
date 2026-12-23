package repository

import (
	"video_feed_system/internal/model"

	"gorm.io/gorm"
)

type VideoRepository struct {
	db *gorm.DB
}

func NewVideoRepository(db *gorm.DB) *VideoRepository {
	return &VideoRepository{db: db}
}

// 发布视频：往 videos 表插一条记录
func (repo *VideoRepository) Create(video *model.Video) error {
	return repo.db.Create(video).Error
}

// 查全站最新视频（按发布时间倒序）
func (repo *VideoRepository) ListLatest(limit int) ([]model.Video, error) {
	var videos []model.Video
	err := repo.db.Order("created_at DESC").Limit(limit).Find(&videos).Error
	return videos, err
}

// 查某个作者发布的视频（按发布时间倒序）
func (repo *VideoRepository) ListByAuthor(authorID int64, limit int) ([]model.Video, error) {
	var videos []model.Video
	err := repo.db.Where("author_id = ?", authorID).Order("created_at DESC").Limit(limit).Find(&videos).Error
	return videos, err
}

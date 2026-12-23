package service

import (
	"video_feed_system/internal/model"
	"video_feed_system/internal/repository"
)

type VideoService struct {
	repo *repository.VideoRepository
}

func NewVideoService(repo *repository.VideoRepository) *VideoService {
	return &VideoService{repo: repo}
}

// Publish 发布视频,发布完之后要返回video结构体
func (svc *VideoService) Publish(authorID int64, title, description, videoURL, coverURL string) (*model.Video, error) {
	video := &model.Video{
		AuthorID:    authorID,
		Title:       title,
		Description: description,
		VideoURL:    videoURL,
		CoverURL:    coverURL,
	}
	if err := svc.repo.Create(video); err != nil {
		return nil, err
	}
	return video, nil
}

// ListLatest 获取全站最新视频列表
func (svc *VideoService) ListLatest(limit int) ([]model.Video, error) {
	limit = normalizeLimit(limit)
	return svc.repo.ListLatest(limit)
}

// ListByAuthor 获取某个作者的视频列表
func (svc *VideoService) ListByAuthor(authorID int64, limit int) ([]model.Video, error) {
	limit = normalizeLimit(limit)
	return svc.repo.ListByAuthor(authorID, limit)
}

// 统一兜底分页条数，避免前端传 0 或超大数字把数据库拉垮
func normalizeLimit(limit int) int {
	if limit <= 0 {
		return 20
	}
	if limit > 50 {
		return 50
	}
	return limit
}

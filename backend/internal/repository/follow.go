package repository

import (
	"errors"
	"video_feed_system/internal/model"

	"gorm.io/gorm"
)

var ErrNotFollowing = errors.New("尚未关注该用户")

type FollowRepository struct {
	db *gorm.DB
}

func NewFollowRepository(db *gorm.DB) *FollowRepository {
	return &FollowRepository{db: db}
}

// Exists 判断 followerID 是否已经关注了 vloggerID
func (repo *FollowRepository) IsFollowed(followerID, vloggerID int64) (bool, error) {
	var count int64
	err := repo.db.Model(&model.Follow{}).Where("follower_id = ? AND vlogger_id = ?", followerID, vloggerID).Count(&count).Error
	return count > 0, err
}

// Follow 关注博主
func (repo *FollowRepository) Follow(followerID, vloggerID int64) error {
	follow := &model.Follow{
		FollowerID: followerID,
		VloggerID:  vloggerID,
	}
	//有唯一约束拦着错误
	return repo.db.Create(follow).Error
}

// Unfollow 取消关注
func (repo *FollowRepository) Unfollow(followerID, vloggerID int64) error {
	res := repo.db.Where("follower_id = ? AND vlogger_id = ?", followerID, vloggerID).Delete(&model.Follow{})
	//出问题
	if res.Error != nil {
		return res.Error
	}
	//不存在followerID,关注vloggerID
	if res.RowsAffected == 0 {
		return ErrNotFollowing
	}
	//正常取消关注
	return nil
}

// ListFollowing 查我关注的博主列表（按关注时间倒序）
func (repo *FollowRepository) ListFollowing(followerID int64) ([]model.Account, error) {
	var accounts []model.Account
	//联表查询，把 follows 这张表拼进来accounts表
	err := repo.db.Joins("JOIN follows ON follows.vlogger_id = accounts.id").Where("follows.follower_id = ?", followerID).Order("follows.created_at DESC").Find(&accounts).Error
	return accounts, err
}

// ListFollowers 查我的粉丝列表（按关注时间倒序）
func (repo *FollowRepository) ListFollowers(vloggerID int64) ([]model.Account, error) {
	var accounts []model.Account
	//联表查询，把 follows 这张表拼进来accounts表
	err := repo.db.Joins("JOIN follows ON follows.follower_id = accounts.id").Where("follows.vlogger_id = ?", vloggerID).Order("follows.created_at DESC").Find(&accounts).Error
	return accounts, err
}

// CountFollowing 统计某人关注的博主数量
func (repo *FollowRepository) CountFollowing(followerID int64) (int64, error) {
	var count int64
	err := repo.db.Model(&model.Follow{}).Where("follower_id = ?", followerID).Count(&count).Error
	return count, err
}

// CountFollowers 统计某人的粉丝数量
func (repo *FollowRepository) CountFollowers(vloggerID int64) (int64, error) {
	var count int64
	err := repo.db.Model(&model.Follow{}).Where("vlogger_id = ?", vloggerID).Count(&count).Error
	return count, err
}

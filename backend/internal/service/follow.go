package service

import (
	"errors"
	"video_feed_system/internal/model"
	"video_feed_system/internal/repository"

	"gorm.io/gorm"
)

type FollowService struct {
	repo *repository.FollowRepository
	//Follow 这个业务不止碰 follows 表，还要先确认目标用户在 accounts 表里存在
	accountRepo *repository.AccountRepository
}

func NewFollowService(repo *repository.FollowRepository, accountRepo *repository.AccountRepository) *FollowService {
	return &FollowService{repo: repo, accountRepo: accountRepo}
}

// Service 层要用自己定义的业务错误，告诉上层失败的原因是什么，而不是只丢一句笼统的 err。
var (
	ErrCannotFollowSelf = errors.New("不能关注自己")
	ErrAlreadyFollowing = errors.New("已经关注过该用户")
	ErrVloggerNotFound  = errors.New("目标用户不存在")
	ErrNotFollowing     = repository.ErrNotFollowing // 转发出去给 Handler 用
)

// Follow：关注博主
func (svc *FollowService) Follow(followerID, vloggerID int64) error {
	// 1. 不能关注自己
	if followerID == vloggerID {
		return ErrCannotFollowSelf
	}

	// 2. 目标博主必须存在（followerID 一般来自 JWT，通常不用再查了，只查vloggerID）
	if _, err := svc.accountRepo.FindByID(vloggerID); err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) { //因为handler层要根据不同的失败返回不同的状态码，需要分清楚
			return ErrVloggerNotFound
		}
		return err
	}

	// 3. 不能重复关注（比直接撞唯一索引更友好）
	followed, err := svc.repo.IsFollowed(followerID, vloggerID)
	if err != nil {
		return err
	}
	if followed {
		return ErrAlreadyFollowing
	}

	// 4. 真正写入
	if err := svc.repo.Follow(followerID, vloggerID); err != nil {
		return err
	}

	return nil
}

// Unfollow：取消关注
func (svc *FollowService) UnFollow(followerID, vloggerID int64) error {
	if err := svc.repo.UnFollow(followerID, vloggerID); err != nil {
		return err
	}
	return nil
}

// ListFollowing：查我关注的博主列表
func (svc *FollowService) ListFollowing(accountID int64) ([]model.Account, error) {
	return svc.repo.ListFollowing(accountID)
}

// ListFollowers：查我的粉丝列表
func (svc *FollowService) ListFollowers(accountID int64) ([]model.Account, error) {
	return svc.repo.ListFollowers(accountID)
}

// GetCounts：查关注数和粉丝数
func (svc *FollowService) GetCounts(accountID int64) (int64, int64, error) {
	followingcount, err := svc.repo.CountFollowing(accountID)
	if err != nil {
		return 0, 0, err
	}
	followerscount, err := svc.repo.CountFollowers(accountID)
	if err != nil {
		return 0, 0, err
	}
	return followingcount, followerscount, nil
}

package service

import (
	"errors"
	"video_feed_system/internal/model"
	"video_feed_system/internal/repository"

	"golang.org/x/crypto/bcrypt"
	"gorm.io/gorm"
)

type AccountService struct {
	repo *repository.AccountRepository
}

func NewAccountService(repo *repository.AccountRepository) *AccountService {
	return &AccountService{repo: repo}
}
func (s *AccountService) Register(username, password string) (*model.Account, error) {
	// 1. 查用户名是否已经被注册
	_, err := s.repo.FindByUsername(username)
	if err == nil {
		return nil, errors.New("用户名已存在")
	}
	if !errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, err // 不是“没查到”，说明数据库本身出错了
	}

	// 2. 用 bcrypt 给明文密码加密
	hash, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
	if err != nil {
		return nil, err
	}

	// 3. 构造 Account 并写入数据库
	account := &model.Account{
		Username:     username,
		PasswordHash: string(hash),
	}
	//真正的注册步骤
	if err := s.repo.Create(account); err != nil {
		return nil, err
	}

	return account, nil
}

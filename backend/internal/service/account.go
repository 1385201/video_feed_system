package service

import (
	"errors"
	"video_feed_system/internal/model"
	"video_feed_system/internal/repository"
	"video_feed_system/pkg/jwt"

	"golang.org/x/crypto/bcrypt"
	"gorm.io/gorm"
)

type AccountService struct {
	repo      *repository.AccountRepository
	jwtSecret string
}

func NewAccountService(repo *repository.AccountRepository, jwtSecret string) *AccountService {
	return &AccountService{repo: repo, jwtSecret: jwtSecret}
}

// 注册：参数：用户名，密码；返回值：account+err
func (svc *AccountService) Register(username, password string) (*model.Account, error) {
	// 1. 查用户名是否已经被注册
	_, err := svc.repo.FindByUsername(username)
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
	if err := svc.repo.Create(account); err != nil {
		return nil, err
	}

	return account, nil
}

// 登录：参数：用户名，密码；返回值：account+err
func (svc *AccountService) Login(username, password string) (*model.Account, string, error) {
	// 1. 按用户名查账号
	account, err := svc.repo.FindByUsername(username)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, "", errors.New("用户名或密码错误")
		}
		return nil, "", err
	}

	// 2. 用 bcrypt 对比明文密码和库里的哈希值
	if err := bcrypt.CompareHashAndPassword([]byte(account.PasswordHash), []byte(password)); err != nil {
		return nil, "", errors.New("用户名或密码错误")
	}

	// 密码验证通过，签发 JWT
	token, err := jwt.GenerateToken(account.ID, svc.jwtSecret)
	if err != nil {
		return nil, "", err
	}
	return account, token, nil
}

fun (svc *AccountService)FindByID(id int64)(*model.Account)
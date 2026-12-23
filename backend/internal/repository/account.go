package repository

import (
	"video_feed_system/internal/model"

	"gorm.io/gorm"
)

type AccountRepository struct {
	db *gorm.DB
}

func NewAccountRepository(db *gorm.DB) *AccountRepository {
	return &AccountRepository{db: db}
}

// 按用户名查账号（注册查重、后面登录都会用它）
func (r *AccountRepository) FindByUsername(username string) (*model.Account, error) {
	var account model.Account
	err := r.db.Where("username = ?", username).First(&account).Error
	if err != nil {
		return nil, err
	}
	return &account, nil
}

// 往 accounts 表插入新账号
func (r *AccountRepository) Create(account *model.Account) error {
	return r.db.Create(account).Error
}

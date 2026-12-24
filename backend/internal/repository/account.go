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

// 往 accounts 表插入新账号
func (repo *AccountRepository) Create(account *model.Account) error {
	return repo.db.Create(account).Error
}

// 按用户名查账号（注册查重、后面登录都会用它）
func (repo *AccountRepository) FindByUsername(username string) (*model.Account, error) {
	var account model.Account
	err := repo.db.Where("username = ?", username).First(&account).Error
	if err != nil {
		return nil, err
	}
	return &account, nil
}

// 按照账户id查账号
func (repo *AccountRepository) FindByID(id int64) (*model.Account, error) {
	var account model.Account
	if err := repo.db.Where("id = ?", id).First(&account).Error; err != nil {
		return nil, err
	}

	return &account, nil
}

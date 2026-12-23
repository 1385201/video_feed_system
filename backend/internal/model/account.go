package model

import "time"

type Account struct {
	ID           int64  `gorm:"primaryKey;autoIncrement" json:"id"`                    //主键，自增，与JSON格式里的id相对应
	Username     string `gorm:"type:varchar(64);uniqueIndex;not null" json:"username"` //数据库里的类型varchar(64)，建立唯一索引（不可以重复），不能为空，与username对应
	PasswordHash string `gorm:"type:varchar(255);not null" json:"-"`                   //数据库里的类型是varchar(255);不能为空；序列化或反序列化时忽略这个字段
	//简介
	Avatar        string    `gorm:"type:varchar(255);default:''" json:"avatar"` //数据库里的类型是varchar(255)；默认值为""；json里对应avatar
	FollowerCount int64     `gorm:"not null;default:0" json:"follower_count"`   //不能为空，默认为0，json里对应follower_count
	FollowCount   int64     `gorm:"not null;default:0" json:"follow_count"`     //不能为空，默认为0，json里对应follow_count
	CreatedAt     time.Time `json:"created_at"`                                 //JSON里对应created_at
	UpdatedAt     time.Time `json:"updated_at"`                                 //JSON里对应updated_at
}

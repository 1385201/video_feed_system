package model

import "time"

type Follow struct {
	ID int64 `gorm:"primaryKey;autoIncrement" json:"id"`
	//关注者，uniqueIndex是为了给（follower_id，followee_id）
	FollowerID int64 `gorm:"not null;uniqueIndex:idx_follower_followee,priority:1" json:"follower_id"`
	//被关注者,index是为了给followee_id，建立索引
	FolloweeID int64     `gorm:"not null;uniqueIndex:idx_follower_followee,priority:2;index" json:"followee_id"`
	CreatedAt  time.Time `json:"created_at"`
}

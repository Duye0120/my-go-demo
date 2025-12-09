package model

import (
	"errors"
)

type User struct {
	ID       uint64 `json:"id" gorm:"primaryKey"`
	Name     string `json:"name" gorm:"not null"`
	Age      int    `json:"age" gorm:"not null"`
	Password string `json:"-" gorm:"not null"` // 不返回给前端
}

// 在 model 或单独的 errors 包中
var (
	ErrUserNotFound = errors.New("用户不存在")
	ErrDeleteFailed = errors.New("删除用户失败")
)

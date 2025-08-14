package models

import (
	"time"

	"gorm.io/gorm"
)

// User 사용자 모델
type User struct {
	ID        uint           `json:"id" gorm:"primaryKey;autoIncrement"`
	Name      string         `json:"name" gorm:"not null"`
	Email     string         `json:"email" gorm:"uniqueIndex;not null"`
	Age       int            `json:"age" gorm:"not null"`
	CreatedAt time.Time      `json:"created_at" gorm:"autoCreateTime"`
	UpdatedAt time.Time      `json:"updated_at" gorm:"autoUpdateTime"`
	DeletedAt gorm.DeletedAt `json:"deleted_at,omitempty" gorm:"index"`
}

// CreateUserRequest 사용자 생성 요청
type CreateUserRequest struct {
	Name  string `json:"name" binding:"required"`
	Email string `json:"email" binding:"required,email"`
	Age   int    `json:"age" binding:"required,min=1,max=150"`
}

// UpdateUserRequest 사용자 수정 요청
type UpdateUserRequest struct {
	Name string `json:"name" binding:"required"`
	Age  int    `json:"age" binding:"required,min=1,max=150"`
}

// UserResponse API 응답용 사용자 정보
type UserResponse struct {
	Success bool   `json:"success"`
	Message string `json:"message,omitempty"`
	Data    *User  `json:"data,omitempty"`
}

// UsersResponse 여러 사용자 조회 응답
type UsersResponse struct {
	Success bool   `json:"success"`
	Message string `json:"message,omitempty"`
	Data    []User `json:"data,omitempty"`
}

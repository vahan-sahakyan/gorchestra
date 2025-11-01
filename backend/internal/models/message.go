package models

import (
	"time"

	"gorm.io/gorm"
)

// Message represents a message in the system
type Message struct {
	ID        uint           `json:"id" gorm:"primaryKey"`
	Content   string         `json:"content" gorm:"not null"`
	Topic     string         `json:"topic" gorm:"not null"`
	Status    string         `json:"status" gorm:"default:'pending'"`
	CreatedAt time.Time      `json:"created_at"`
	UpdatedAt time.Time      `json:"updated_at"`
	DeletedAt gorm.DeletedAt `json:"-" gorm:"index"`
}

// CreateMessageRequest represents the request payload for creating a message
type CreateMessageRequest struct {
	Content string `json:"content" binding:"required" example:"Hello, World!"`
	Topic   string `json:"topic" binding:"required" example:"notifications"`
}

// MessageResponse represents the response payload for a message
type MessageResponse struct {
	ID        uint      `json:"id" example:"1"`
	Content   string    `json:"content" example:"Hello, World!"`
	Topic     string    `json:"topic" example:"notifications"`
	Status    string    `json:"status" example:"sent"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

package models

import (
	"time"
)

// User represents a chat user
type User struct {
	ID        uint      `json:"id" gorm:"primaryKey"`
	Username  string    `json:"username" gorm:"unique;not null"`
	Email     string    `json:"email" gorm:"unique;not null"`
	Password  string    `json:"-" gorm:"not null"`
	IsOnline  bool      `json:"is_online" gorm:"default:false"`
	LastSeen  time.Time `json:"last_seen"`
	Rooms     []Room    `json:"rooms,omitempty" gorm:"many2many:room_members;"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

// Room represents a chat room
type Room struct {
	ID          uint      `json:"id" gorm:"primaryKey"`
	Name        string    `json:"name" gorm:"unique;not null"`
	Description string    `json:"description"`
	IsPrivate   bool      `json:"is_private" gorm:"default:false"`
	CreatedBy   uint      `json:"created_by"`
	Creator     User      `json:"creator" gorm:"foreignKey:CreatedBy"`
	Members     []User    `json:"members" gorm:"many2many:room_members;"`
	CreatedAt   time.Time `json:"created_at"`
	UpdatedAt   time.Time `json:"updated_at"`
}

// ChatMessage represents a chat message with enhanced features
type ChatMessage struct {
	ID          uint              `json:"id" gorm:"primaryKey"`
	RoomID      uint              `json:"room_id" gorm:"not null"`
	Room        Room              `json:"room" gorm:"foreignKey:RoomID"`
	UserID      uint              `json:"user_id" gorm:"not null"`
	User        User              `json:"user" gorm:"foreignKey:UserID"`
	Content     string            `json:"content" gorm:"not null"`
	MessageType string            `json:"message_type" gorm:"default:'text'"` // text, image, file, system
	ReplyToID   *uint             `json:"reply_to_id,omitempty"`
	ReplyTo     *ChatMessage      `json:"reply_to,omitempty" gorm:"foreignKey:ReplyToID"`
	Reactions   []MessageReaction `json:"reactions" gorm:"foreignKey:MessageID"`
	EditedAt    *time.Time        `json:"edited_at,omitempty"`
	IsDeleted   bool              `json:"is_deleted" gorm:"default:false"`
	CreatedAt   time.Time         `json:"created_at"`
	UpdatedAt   time.Time         `json:"updated_at"`
}

// MessageReaction represents emoji reactions to messages
type MessageReaction struct {
	ID        uint      `json:"id" gorm:"primaryKey"`
	MessageID uint      `json:"message_id" gorm:"not null"`
	UserID    uint      `json:"user_id" gorm:"not null"`
	User      User      `json:"user" gorm:"foreignKey:UserID"`
	Emoji     string    `json:"emoji" gorm:"not null"`
	CreatedAt time.Time `json:"created_at"`
}

// UserPresence represents user activity status
type UserPresence struct {
	UserID    uint      `json:"user_id" gorm:"primaryKey"`
	User      User      `json:"user" gorm:"foreignKey:UserID"`
	RoomID    uint      `json:"room_id" gorm:"primaryKey"`
	Room      Room      `json:"room" gorm:"foreignKey:RoomID"`
	IsTyping  bool      `json:"is_typing" gorm:"default:false"`
	LastSeen  time.Time `json:"last_seen"`
	UpdatedAt time.Time `json:"updated_at"`
}

// WebSocket event types
type WSEventType string

const (
	EventMessageNew     WSEventType = "message_new"
	EventMessageEdit    WSEventType = "message_edit"
	EventMessageDelete  WSEventType = "message_delete"
	EventUserJoin       WSEventType = "user_join"
	EventUserLeave      WSEventType = "user_leave"
	EventUserTyping     WSEventType = "user_typing"
	EventUserOnline     WSEventType = "user_online"
	EventUserOffline    WSEventType = "user_offline"
	EventReactionAdd    WSEventType = "reaction_add"
	EventReactionRemove WSEventType = "reaction_remove"
)

// WSMessage represents WebSocket message structure
type WSMessage struct {
	Event  WSEventType `json:"event"`
	RoomID uint        `json:"room_id"`
	UserID uint        `json:"user_id"`
	Data   interface{} `json:"data"`
	Time   time.Time   `json:"time"`
}

// Request/Response DTOs
type CreateUserRequest struct {
	Username string `json:"username" binding:"required,min=3,max=50"`
	Email    string `json:"email" binding:"required,email"`
	Password string `json:"password" binding:"required,min=6"`
}

type LoginRequest struct {
	Username string `json:"username" binding:"required"`
	Password string `json:"password" binding:"required"`
}

type CreateRoomRequest struct {
	Name        string `json:"name" binding:"required,min=1,max=100"`
	Description string `json:"description"`
	IsPrivate   bool   `json:"is_private"`
}

type SendMessageRequest struct {
	Content     string `json:"content" binding:"required"`
	MessageType string `json:"message_type"`
	ReplyToID   *uint  `json:"reply_to_id,omitempty"`
}

type AddReactionRequest struct {
	Emoji string `json:"emoji" binding:"required"`
}

type JoinRoomRequest struct {
	RoomID uint `json:"room_id" binding:"required"`
}

// Kafka event structures
type KafkaEvent struct {
	Type      string      `json:"type"`
	Timestamp time.Time   `json:"timestamp"`
	UserID    uint        `json:"user_id"`
	RoomID    uint        `json:"room_id,omitempty"`
	Data      interface{} `json:"data"`
}

type MessageEvent struct {
	Message ChatMessage `json:"message"`
	Action  string      `json:"action"` // create, update, delete
}

type UserEvent struct {
	User   User   `json:"user"`
	Action string `json:"action"` // online, offline, join, leave, typing
}

type ReactionEvent struct {
	Reaction MessageReaction `json:"reaction"`
	Action   string          `json:"action"` // add, remove
}

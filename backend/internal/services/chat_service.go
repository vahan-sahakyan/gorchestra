package services

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"time"

	"golang.org/x/crypto/bcrypt"
	"gorm.io/gorm"

	"backend/internal/models"
	"backend/pkg/kafka"
)

type ChatService struct {
	db       *gorm.DB
	producer *kafka.Producer
}

func NewChatService(db *gorm.DB, producer *kafka.Producer) *ChatService {
	return &ChatService{
		db:       db,
		producer: producer,
	}
}

// User Management
func (s *ChatService) CreateUser(ctx context.Context, req models.CreateUserRequest) (*models.User, error) {
	// Check if user exists
	var existingUser models.User
	if err := s.db.Where("username = ? OR email = ?", req.Username, req.Email).First(&existingUser).Error; err == nil {
		return nil, errors.New("user already exists")
	}

	// Hash password
	hashedPassword, err := bcrypt.GenerateFromPassword([]byte(req.Password), bcrypt.DefaultCost)
	if err != nil {
		return nil, fmt.Errorf("failed to hash password: %w", err)
	}

	user := models.User{
		Username: req.Username,
		Email:    req.Email,
		Password: string(hashedPassword),
		IsOnline: false,
	}

	if err := s.db.Create(&user).Error; err != nil {
		return nil, fmt.Errorf("failed to create user: %w", err)
	}

	// Publish user created event
	s.publishKafkaEvent("user.created", user.ID, 0, models.UserEvent{
		User:   user,
		Action: "create",
	})

	return &user, nil
}

func (s *ChatService) LoginUser(ctx context.Context, req models.LoginRequest) (*models.User, error) {
	var user models.User
	if err := s.db.Where("username = ?", req.Username).First(&user).Error; err != nil {
		return nil, errors.New("invalid credentials")
	}

	if err := bcrypt.CompareHashAndPassword([]byte(user.Password), []byte(req.Password)); err != nil {
		return nil, errors.New("invalid credentials")
	}

	// Update user status
	user.IsOnline = true
	user.LastSeen = time.Now()
	s.db.Save(&user)

	// Publish user online event
	s.publishKafkaEvent("user.online", user.ID, 0, models.UserEvent{
		User:   user,
		Action: "online",
	})

	return &user, nil
}

func (s *ChatService) LogoutUser(ctx context.Context, userID uint) error {
	var user models.User
	if err := s.db.First(&user, userID).Error; err != nil {
		return err
	}

	user.IsOnline = false
	user.LastSeen = time.Now()
	s.db.Save(&user)

	// Publish user offline event
	s.publishKafkaEvent("user.offline", user.ID, 0, models.UserEvent{
		User:   user,
		Action: "offline",
	})

	return nil
}

// Room Management
func (s *ChatService) CreateRoom(ctx context.Context, req models.CreateRoomRequest, creatorID uint) (*models.Room, error) {
	room := models.Room{
		Name:        req.Name,
		Description: req.Description,
		IsPrivate:   req.IsPrivate,
		CreatedBy:   creatorID,
	}

	if err := s.db.Create(&room).Error; err != nil {
		return nil, fmt.Errorf("failed to create room: %w", err)
	}

	// Auto-join creator to room
	s.JoinRoom(ctx, room.ID, creatorID)

	return &room, nil
}

func (s *ChatService) JoinRoom(ctx context.Context, roomID, userID uint) error {
	var room models.Room
	var user models.User

	if err := s.db.First(&room, roomID).Error; err != nil {
		return errors.New("room not found")
	}

	if err := s.db.First(&user, userID).Error; err != nil {
		return errors.New("user not found")
	}

	// Add user to room members
	if err := s.db.Model(&room).Association("Members").Append(&user); err != nil {
		return fmt.Errorf("failed to join room: %w", err)
	}

	// Create or update user presence
	presence := models.UserPresence{
		UserID:   userID,
		RoomID:   roomID,
		LastSeen: time.Now(),
	}
	s.db.Save(&presence)

	// Publish user join event
	s.publishKafkaEvent("user.join", userID, roomID, models.UserEvent{
		User:   user,
		Action: "join",
	})

	return nil
}

func (s *ChatService) LeaveRoom(ctx context.Context, roomID, userID uint) error {
	var room models.Room
	var user models.User

	if err := s.db.First(&room, roomID).Error; err != nil {
		return errors.New("room not found")
	}

	if err := s.db.First(&user, userID).Error; err != nil {
		return errors.New("user not found")
	}

	// Remove user from room members
	if err := s.db.Model(&room).Association("Members").Delete(&user); err != nil {
		return fmt.Errorf("failed to leave room: %w", err)
	}

	// Delete user presence
	s.db.Where("user_id = ? AND room_id = ?", userID, roomID).Delete(&models.UserPresence{})

	// Publish user leave event
	s.publishKafkaEvent("user.leave", userID, roomID, models.UserEvent{
		User:   user,
		Action: "leave",
	})

	return nil
}

func (s *ChatService) GetRooms(ctx context.Context, userID uint) ([]models.Room, error) {
	var user models.User
	if err := s.db.First(&user, userID).Error; err != nil {
		return nil, err
	}

	var rooms []models.Room
	err := s.db.Model(&user).Association("Rooms").Find(&rooms)
	return rooms, err
}

func (s *ChatService) GetAllPublicRooms(ctx context.Context) ([]models.Room, error) {
	var rooms []models.Room
	err := s.db.Preload("Creator").Where("is_private = ?", false).Find(&rooms).Error
	return rooms, err
}

func (s *ChatService) GetRoomByID(ctx context.Context, roomID, userID uint) (*models.Room, error) {
	var room models.Room

	// First check if room exists
	if err := s.db.First(&room, roomID).Error; err != nil {
		return nil, errors.New("room not found")
	}

	// Check if user has access to this room (either public or user is a member)
	if !room.IsPrivate {
		// Public room - preload creator info
		if err := s.db.Preload("Creator").First(&room, roomID).Error; err != nil {
			return nil, errors.New("room not found")
		}
		return &room, nil
	}

	// Private room - check membership
	var count int64
	s.db.Table("room_members").Where("room_id = ? AND user_id = ?", roomID, userID).Count(&count)
	if count == 0 {
		return nil, errors.New("access denied - not a member of this private room")
	}

	// User is member - preload creator info
	if err := s.db.Preload("Creator").First(&room, roomID).Error; err != nil {
		return nil, errors.New("room not found")
	}

	return &room, nil
}

// Message Management
func (s *ChatService) SendMessage(ctx context.Context, req models.SendMessageRequest, roomID, userID uint) (*models.ChatMessage, error) {
	// Verify user is in room
	var count int64
	s.db.Table("room_members").Where("room_id = ? AND user_id = ?", roomID, userID).Count(&count)
	if count == 0 {
		return nil, errors.New("user not in room")
	}

	message := models.ChatMessage{
		RoomID:      roomID,
		UserID:      userID,
		Content:     req.Content,
		MessageType: req.MessageType,
		ReplyToID:   req.ReplyToID,
	}

	if message.MessageType == "" {
		message.MessageType = "text"
	}

	if err := s.db.Create(&message).Error; err != nil {
		return nil, fmt.Errorf("failed to create message: %w", err)
	}

	// Load relationships for response
	s.db.Preload("User").Preload("ReplyTo").Preload("ReplyTo.User").First(&message, message.ID)

	// Publish message event
	s.publishKafkaEvent("message.created", userID, roomID, models.MessageEvent{
		Message: message,
		Action:  "create",
	})

	return &message, nil
}

func (s *ChatService) GetMessages(ctx context.Context, roomID, userID uint, limit, offset int) ([]models.ChatMessage, error) {
	// Verify user is in room
	var count int64
	s.db.Table("room_members").Where("room_id = ? AND user_id = ?", roomID, userID).Count(&count)
	if count == 0 {
		return nil, errors.New("user not in room")
	}

	var messages []models.ChatMessage
	err := s.db.Where("room_id = ? AND is_deleted = ?", roomID, false).
		Preload("User").
		Preload("ReplyTo").
		Preload("ReplyTo.User").
		Preload("Reactions").
		Preload("Reactions.User").
		Order("created_at DESC").
		Limit(limit).
		Offset(offset).
		Find(&messages).Error

	return messages, err
}

func (s *ChatService) EditMessage(ctx context.Context, messageID, userID uint, newContent string) (*models.ChatMessage, error) {
	var message models.ChatMessage
	if err := s.db.First(&message, messageID).Error; err != nil {
		return nil, errors.New("message not found")
	}

	if message.UserID != userID {
		return nil, errors.New("unauthorized")
	}

	now := time.Now()
	message.Content = newContent
	message.EditedAt = &now

	if err := s.db.Save(&message).Error; err != nil {
		return nil, fmt.Errorf("failed to update message: %w", err)
	}

	// Publish message edit event
	s.publishKafkaEvent("message.edited", userID, message.RoomID, models.MessageEvent{
		Message: message,
		Action:  "update",
	})

	return &message, nil
}

func (s *ChatService) DeleteMessage(ctx context.Context, messageID, userID uint) error {
	var message models.ChatMessage
	if err := s.db.First(&message, messageID).Error; err != nil {
		return errors.New("message not found")
	}

	if message.UserID != userID {
		return errors.New("unauthorized")
	}

	message.IsDeleted = true
	if err := s.db.Save(&message).Error; err != nil {
		return fmt.Errorf("failed to delete message: %w", err)
	}

	// Publish message delete event
	s.publishKafkaEvent("message.deleted", userID, message.RoomID, models.MessageEvent{
		Message: message,
		Action:  "delete",
	})

	return nil
}

// Reactions
func (s *ChatService) AddReaction(ctx context.Context, messageID, userID uint, emoji string) (*models.MessageReaction, error) {
	// Check if reaction already exists
	var existing models.MessageReaction
	if err := s.db.Where("message_id = ? AND user_id = ? AND emoji = ?", messageID, userID, emoji).First(&existing).Error; err == nil {
		return &existing, nil
	}

	reaction := models.MessageReaction{
		MessageID: messageID,
		UserID:    userID,
		Emoji:     emoji,
	}

	if err := s.db.Create(&reaction).Error; err != nil {
		return nil, fmt.Errorf("failed to add reaction: %w", err)
	}

	s.db.Preload("User").First(&reaction, reaction.ID)

	// Get room ID from message
	var message models.ChatMessage
	s.db.First(&message, messageID)

	// Publish reaction event
	s.publishKafkaEvent("reaction.added", userID, message.RoomID, models.ReactionEvent{
		Reaction: reaction,
		Action:   "add",
	})

	return &reaction, nil
}

// User Presence
func (s *ChatService) UpdateTypingStatus(ctx context.Context, roomID, userID uint, isTyping bool) error {
	var presence models.UserPresence
	s.db.Where("room_id = ? AND user_id = ?", roomID, userID).FirstOrCreate(&presence, models.UserPresence{
		RoomID: roomID,
		UserID: userID,
	})

	presence.IsTyping = isTyping
	presence.UpdatedAt = time.Now()
	s.db.Save(&presence)

	// Publish typing event
	var user models.User
	s.db.First(&user, userID)

	s.publishKafkaEvent("user.typing", userID, roomID, models.UserEvent{
		User:   user,
		Action: "typing",
	})

	return nil
}

func (s *ChatService) GetRoomUsers(ctx context.Context, roomID uint) ([]models.User, error) {
	var room models.Room
	if err := s.db.Preload("Members").First(&room, roomID).Error; err != nil {
		return nil, err
	}

	return room.Members, nil
}

// Helper function to publish Kafka events
func (s *ChatService) publishKafkaEvent(eventType string, userID, roomID uint, data interface{}) {
	event := models.KafkaEvent{
		Type:      eventType,
		Timestamp: time.Now(),
		UserID:    userID,
		RoomID:    roomID,
		Data:      data,
	}

	eventBytes, _ := json.Marshal(event)

	// Determine topic based on event type
	topic := "chat.events"
	if roomID > 0 {
		topic = fmt.Sprintf("room.%d", roomID)
	}

	s.producer.SendMessage(topic, string(eventBytes))
}

package services

import (
	"context"
	"fmt"
	"log"

	"github.com/go-resty/resty/v2"
	"github.com/samber/lo"
	"gorm.io/gorm"

	"backend/internal/models"
	"backend/pkg/kafka"
)

// MessageService handles business logic for messages
type MessageService struct {
	db         *gorm.DB
	producer   *kafka.Producer
	httpClient *resty.Client
}

// NewMessageService creates a new message service
func NewMessageService(db *gorm.DB, producer *kafka.Producer) *MessageService {
	client := resty.New()
	client.SetBaseURL("http://localhost:8080") // Can be configured via env

	return &MessageService{
		db:         db,
		producer:   producer,
		httpClient: client,
	}
}

// CreateMessage creates a message and handles all related operations
func (s *MessageService) CreateMessage(ctx context.Context, req models.CreateMessageRequest) (*models.MessageResponse, error) {
	// Create message in database
	message := models.Message{
		Content: req.Content,
		Topic:   req.Topic,
		Status:  "pending",
	}

	if err := s.db.Create(&message).Error; err != nil {
		return nil, fmt.Errorf("failed to create message: %w", err)
	}

	// Send message to Kafka
	kafkaMessage := map[string]interface{}{
		"id":      message.ID,
		"content": message.Content,
		"topic":   message.Topic,
	}

	if err := s.producer.SendMessage(req.Topic, kafkaMessage); err != nil {
		// Update status to failed
		s.db.Model(&message).Update("status", "failed")
		return nil, fmt.Errorf("failed to send message to Kafka: %w", err)
	}

	// Update status to sent
	s.db.Model(&message).Update("status", "sent")

	response := &models.MessageResponse{
		ID:        message.ID,
		Content:   message.Content,
		Topic:     message.Topic,
		Status:    "sent",
		CreatedAt: message.CreatedAt,
		UpdatedAt: message.UpdatedAt,
	}

	return response, nil
}

// GetMessages retrieves messages with filtering and pagination using lo utilities
func (s *MessageService) GetMessages(ctx context.Context, limit, offset int, status string) ([]models.MessageResponse, error) {
	var messages []models.Message

	query := s.db.Limit(limit).Offset(offset)

	// Use lo.Ternary for conditional filtering
	if status != "" {
		query = query.Where("status = ?", status)
	}

	if err := query.Find(&messages).Error; err != nil {
		return nil, fmt.Errorf("failed to fetch messages: %w", err)
	}

	// Use lo.Map to transform messages to response DTOs
	responses := lo.Map(messages, func(msg models.Message, _ int) models.MessageResponse {
		return models.MessageResponse{
			ID:        msg.ID,
			Content:   msg.Content,
			Topic:     msg.Topic,
			Status:    msg.Status,
			CreatedAt: msg.CreatedAt,
			UpdatedAt: msg.UpdatedAt,
		}
	})

	return responses, nil
}

// GetMessage retrieves a single message by ID
func (s *MessageService) GetMessage(ctx context.Context, id uint) (*models.MessageResponse, error) {
	var message models.Message
	if err := s.db.First(&message, id).Error; err != nil {
		if err == gorm.ErrRecordNotFound {
			return nil, fmt.Errorf("message not found")
		}
		return nil, fmt.Errorf("failed to fetch message: %w", err)
	}

	response := &models.MessageResponse{
		ID:        message.ID,
		Content:   message.Content,
		Topic:     message.Topic,
		Status:    message.Status,
		CreatedAt: message.CreatedAt,
		UpdatedAt: message.UpdatedAt,
	}

	return response, nil
}

// GetMessagesByTopic gets messages for a specific topic using lo utilities
func (s *MessageService) GetMessagesByTopic(ctx context.Context, topic string) ([]models.MessageResponse, error) {
	var messages []models.Message

	if err := s.db.Where("topic = ?", topic).Find(&messages).Error; err != nil {
		return nil, fmt.Errorf("failed to fetch messages for topic %s: %w", topic, err)
	}

	// Use lo.Map for transformation and lo.Filter for additional filtering if needed
	responses := lo.Map(messages, func(msg models.Message, _ int) models.MessageResponse {
		return models.MessageResponse{
			ID:        msg.ID,
			Content:   msg.Content,
			Topic:     msg.Topic,
			Status:    msg.Status,
			CreatedAt: msg.CreatedAt,
			UpdatedAt: msg.UpdatedAt,
		}
	})

	// Example of using lo.Filter to get only sent messages
	sentMessages := lo.Filter(responses, func(msg models.MessageResponse, _ int) bool {
		return msg.Status == "sent"
	})

	return sentMessages, nil
}

// SendWebhook sends a webhook notification using resty
func (s *MessageService) SendWebhook(ctx context.Context, webhookURL string, payload interface{}) error {
	resp, err := s.httpClient.R().
		SetContext(ctx).
		SetHeader("Content-Type", "application/json").
		SetBody(payload).
		Post(webhookURL)

	if err != nil {
		return fmt.Errorf("failed to send webhook: %w", err)
	}

	if resp.StatusCode() >= 400 {
		return fmt.Errorf("webhook returned error status: %d, body: %s", resp.StatusCode(), resp.String())
	}

	log.Printf("Webhook sent successfully to %s", webhookURL)
	return nil
}

// GetMessageStats returns statistics about messages using lo aggregation functions
func (s *MessageService) GetMessageStats(ctx context.Context) (map[string]interface{}, error) {
	var messages []models.Message

	if err := s.db.Find(&messages).Error; err != nil {
		return nil, fmt.Errorf("failed to fetch messages for stats: %w", err)
	}

	// Use lo functions for statistics
	totalCount := len(messages)

	// Group by status
	statusGroups := lo.GroupBy(messages, func(msg models.Message) string {
		return msg.Status
	})

	statusCounts := lo.MapValues(statusGroups, func(msgs []models.Message, _ string) int {
		return len(msgs)
	})

	// Group by topic
	topicGroups := lo.GroupBy(messages, func(msg models.Message) string {
		return msg.Topic
	})

	topicCounts := lo.MapValues(topicGroups, func(msgs []models.Message, _ string) int {
		return len(msgs)
	})

	// Get unique topics
	uniqueTopics := lo.Uniq(lo.Map(messages, func(msg models.Message, _ int) string {
		return msg.Topic
	}))

	stats := map[string]interface{}{
		"total_messages": totalCount,
		"status_counts":  statusCounts,
		"topic_counts":   topicCounts,
		"unique_topics":  uniqueTopics,
	}

	return stats, nil
}

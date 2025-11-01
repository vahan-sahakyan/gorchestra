package handlers

import (
	"errors"
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"
	"github.com/samber/lo"

	"backend/internal/models"
	"backend/internal/services"
)

const (
	DefaultLimit  = 10
	DefaultOffset = 0
)

var (
	ErrMessageNotFound = errors.New("message not found")
)

type MessageHandlerInterface interface {
	CreateMessage(c *gin.Context)
	GetMessages(c *gin.Context)
	GetMessage(c *gin.Context)
	GetMessagesByTopic(c *gin.Context)
	GetMessageStats(c *gin.Context)
}

type MessageHandler struct {
	messageService *services.MessageService
}

func NewMessageHandler(messageService *services.MessageService) *MessageHandler {
	return &MessageHandler{
		messageService: messageService,
	}
}

// CreateMessage godoc
// @Summary Create a new message
// @Description Create a new message and send it to Kafka
// @Tags messages
// @Accept json
// @Produce json
// @Param message body models.CreateMessageRequest true "Message to create"
// @Success 201 {object} models.MessageResponse
// @Failure 400 {object} map[string]string
// @Failure 500 {object} map[string]string
// @Router /messages [post]
func (h *MessageHandler) CreateMessage(c *gin.Context) {
	var req models.CreateMessageRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	response, err := h.messageService.CreateMessage(c.Request.Context(), req)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusCreated, response)
}

// GetMessages godoc
// @Summary Get all messages
// @Description Get a list of all messages with optional filtering
// @Tags messages
// @Produce json
// @Param limit query int false "Limit the number of results" default(10)
// @Param offset query int false "Offset for pagination" default(0)
// @Param status query string false "Filter by status (pending, sent, failed)"
// @Success 200 {array} models.MessageResponse
// @Failure 500 {object} map[string]string
// @Router /messages [get]
func (h *MessageHandler) GetMessages(c *gin.Context) {
	limit := lo.Ternary(c.Query("limit") != "", parseIntOrDefault(c.Query("limit"), 10), 10)
	offset := lo.Ternary(c.Query("offset") != "", parseIntOrDefault(c.Query("offset"), 0), 0)
	status := c.Query("status")

	responses, err := h.messageService.GetMessages(c.Request.Context(), limit, offset, status)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, responses)
}

// GetMessage godoc
// @Summary Get a message by ID
// @Description Get a specific message by its ID
// @Tags messages
// @Produce json
// @Param id path int true "Message ID"
// @Success 200 {object} models.MessageResponse
// @Failure 404 {object} map[string]string
// @Failure 500 {object} map[string]string
// @Router /messages/{id} [get]
func (h *MessageHandler) GetMessage(c *gin.Context) {
	idStr := c.Param("id")
	id, err := strconv.ParseUint(idStr, 10, 32)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid message ID"})
		return
	}

	response, err := h.messageService.GetMessage(c.Request.Context(), uint(id))
	if err != nil {
		if err.Error() == "message not found" {
			c.JSON(http.StatusNotFound, gin.H{"error": "Message not found"})
			return
		}
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, response)
}

// GetMessagesByTopic godoc
// @Summary Get messages by topic
// @Description Get all sent messages for a specific topic
// @Tags messages
// @Produce json
// @Param topic path string true "Topic name"
// @Success 200 {array} models.MessageResponse
// @Failure 500 {object} map[string]string
// @Router /messages/topic/{topic} [get]
func (h *MessageHandler) GetMessagesByTopic(c *gin.Context) {
	topic := c.Param("topic")
	if topic == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Topic is required"})
		return
	}

	responses, err := h.messageService.GetMessagesByTopic(c.Request.Context(), topic)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, responses)
}

// GetMessageStats godoc
// @Summary Get message statistics
// @Description Get various statistics about messages
// @Tags messages
// @Produce json
// @Success 200 {object} map[string]interface{}
// @Failure 500 {object} map[string]string
// @Router /messages/stats [get]
func (h *MessageHandler) GetMessageStats(c *gin.Context) {
	stats, err := h.messageService.GetMessageStats(c.Request.Context())
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, stats)
}

// Utility function using lo.Ternary for safe int parsing
func parseIntOrDefault(s string, defaultValue int) int {
	if val, err := strconv.Atoi(s); err == nil && val > 0 {
		return val
	}
	return defaultValue
}

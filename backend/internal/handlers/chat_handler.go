package handlers

import (
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"

	"backend/internal/models"
	"backend/internal/services"
)

type ChatHandler struct {
	chatService *services.ChatService
	wsHandler   *WebSocketHandler
}

func NewChatHandler(chatService *services.ChatService, wsHandler *WebSocketHandler) *ChatHandler {
	return &ChatHandler{
		chatService: chatService,
		wsHandler:   wsHandler,
	}
}

// User endpoints
// @Summary Register a new user
// @Description Create a new user account
// @Tags users
// @Accept json
// @Produce json
// @Param request body models.CreateUserRequest true "User registration data"
// @Success 201 {object} models.User
// @Router /api/users/register [post]
func (h *ChatHandler) RegisterUser(c *gin.Context) {
	var req models.CreateUserRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	user, err := h.chatService.CreateUser(c.Request.Context(), req)
	if err != nil {
		c.JSON(http.StatusConflict, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusCreated, user)
}

// @Summary User login
// @Description Authenticate user and return user data
// @Tags users
// @Accept json
// @Produce json
// @Param request body models.LoginRequest true "Login credentials"
// @Success 200 {object} models.User
// @Router /api/users/login [post]
func (h *ChatHandler) LoginUser(c *gin.Context) {
	var req models.LoginRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	user, err := h.chatService.LoginUser(c.Request.Context(), req)
	if err != nil {
		c.JSON(http.StatusUnauthorized, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, user)
}

// @Summary User logout
// @Description Log out user and update status
// @Tags users
// @Param user_id path int true "User ID"
// @Success 200 {object} map[string]string
// @Router /api/users/{user_id}/logout [post]
func (h *ChatHandler) LogoutUser(c *gin.Context) {
	userID, _ := strconv.ParseUint(c.Param("user_id"), 10, 32)

	if err := h.chatService.LogoutUser(c.Request.Context(), uint(userID)); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "Logged out successfully"})
}

// Room endpoints
// @Summary Create a new room
// @Description Create a new chat room
// @Tags rooms
// @Accept json
// @Produce json
// @Param request body models.CreateRoomRequest true "Room data"
// @Param user_id query int true "Creator user ID"
// @Success 201 {object} models.Room
// @Router /api/rooms [post]
func (h *ChatHandler) CreateRoom(c *gin.Context) {
	var req models.CreateRoomRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	userID, _ := strconv.ParseUint(c.Query("user_id"), 10, 32)

	room, err := h.chatService.CreateRoom(c.Request.Context(), req, uint(userID))
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusCreated, room)
}

// @Summary Join a room
// @Description Add user to room members
// @Tags rooms
// @Param room_id path int true "Room ID"
// @Param user_id query int true "User ID"
// @Success 200 {object} map[string]string
// @Router /api/rooms/{room_id}/join [post]
func (h *ChatHandler) JoinRoom(c *gin.Context) {
	roomID, _ := strconv.ParseUint(c.Param("id"), 10, 32)
	userID, _ := strconv.ParseUint(c.Query("user_id"), 10, 32)

	if err := h.chatService.JoinRoom(c.Request.Context(), uint(roomID), uint(userID)); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "Joined room successfully"})
}

// @Summary Leave a room
// @Description Remove user from room members
// @Tags rooms
// @Param room_id path int true "Room ID"
// @Param user_id query int true "User ID"
// @Success 200 {object} map[string]string
// @Router /api/rooms/{room_id}/leave [post]
func (h *ChatHandler) LeaveRoom(c *gin.Context) {
	roomID, _ := strconv.ParseUint(c.Param("id"), 10, 32)
	userID, _ := strconv.ParseUint(c.Query("user_id"), 10, 32)

	if err := h.chatService.LeaveRoom(c.Request.Context(), uint(roomID), uint(userID)); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "Left room successfully"})
}

// @Summary Get user's rooms
// @Description Get all rooms user is a member of
// @Tags rooms
// @Param user_id query int true "User ID"
// @Success 200 {array} models.Room
// @Router /api/rooms [get]
func (h *ChatHandler) GetRooms(c *gin.Context) {
	userID, _ := strconv.ParseUint(c.Query("user_id"), 10, 32)

	rooms, err := h.chatService.GetRooms(c.Request.Context(), uint(userID))
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, rooms)
}

// @Summary Get all public rooms
// @Description Get all public rooms available to join
// @Tags rooms
// @Success 200 {array} models.Room
// @Router /api/rooms/public [get]
func (h *ChatHandler) GetPublicRooms(c *gin.Context) {
	rooms, err := h.chatService.GetAllPublicRooms(c.Request.Context())
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, rooms)
}

// @Summary Get room users
// @Description Get a specific room by its ID
// @Tags rooms
// @Param id path int true "Room ID"
// @Param user_id query int false "User ID (for access control)"
// @Success 200 {object} models.Room
// @Router /api/rooms/{id} [get]
func (h *ChatHandler) GetRoomByID(c *gin.Context) {
	roomID, err := strconv.ParseUint(c.Param("id"), 10, 32)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid room ID"})
		return
	}

	userID, _ := strconv.ParseUint(c.Query("user_id"), 10, 32)

	room, err := h.chatService.GetRoomByID(c.Request.Context(), uint(roomID), uint(userID))
	if err != nil {
		if err.Error() == "room not found" {
			c.JSON(http.StatusNotFound, gin.H{"error": err.Error()})
		} else if err.Error() == "access denied - not a member of this private room" {
			c.JSON(http.StatusForbidden, gin.H{"error": err.Error()})
		} else {
			c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		}
		return
	}

	c.JSON(http.StatusOK, room)
}

// @Summary Get room users
// @Description Get all users in a room
// @Tags rooms
// @Param room_id path int true "Room ID"
// @Success 200 {array} models.User
// @Router /api/rooms/{room_id}/users [get]
func (h *ChatHandler) GetRoomUsers(c *gin.Context) {
	roomID, _ := strconv.ParseUint(c.Param("id"), 10, 32)

	users, err := h.chatService.GetRoomUsers(c.Request.Context(), uint(roomID))
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, users)
}

// Message endpoints
// @Summary Send a message
// @Description Send a new message to a room
// @Tags messages
// @Accept json
// @Produce json
// @Param room_id path int true "Room ID"
// @Param user_id query int true "User ID"
// @Param request body models.SendMessageRequest true "Message data"
// @Success 201 {object} models.ChatMessage
// @Router /api/rooms/{room_id}/messages [post]
func (h *ChatHandler) SendMessage(c *gin.Context) {
	var req models.SendMessageRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	roomID, _ := strconv.ParseUint(c.Param("id"), 10, 32)
	userID, _ := strconv.ParseUint(c.Query("user_id"), 10, 32)

	message, err := h.chatService.SendMessage(c.Request.Context(), req, uint(roomID), uint(userID))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	// Broadcast message to WebSocket clients in the room
	if h.wsHandler != nil {
		h.wsHandler.BroadcastToRoom(uint(roomID), models.EventMessageNew, map[string]interface{}{
			"message": message,
		})
	}

	c.JSON(http.StatusCreated, message)
}

// @Summary Get messages
// @Description Get messages from a room with pagination
// @Tags messages
// @Param room_id path int true "Room ID"
// @Param user_id query int true "User ID"
// @Param limit query int false "Limit" default(50)
// @Param offset query int false "Offset" default(0)
// @Success 200 {array} models.ChatMessage
// @Router /api/rooms/{room_id}/messages [get]
func (h *ChatHandler) GetMessages(c *gin.Context) {
	roomID, _ := strconv.ParseUint(c.Param("id"), 10, 32)
	userID, _ := strconv.ParseUint(c.Query("user_id"), 10, 32)
	limit, _ := strconv.Atoi(c.DefaultQuery("limit", "50"))
	offset, _ := strconv.Atoi(c.DefaultQuery("offset", "0"))

	messages, err := h.chatService.GetMessages(c.Request.Context(), uint(roomID), uint(userID), limit, offset)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, messages)
}

// @Summary Edit a message
// @Description Edit an existing message
// @Tags messages
// @Accept json
// @Produce json
// @Param message_id path int true "Message ID"
// @Param user_id query int true "User ID"
// @Param request body map[string]string true "New message content"
// @Success 200 {object} models.ChatMessage
// @Router /api/messages/{message_id} [put]
func (h *ChatHandler) EditMessage(c *gin.Context) {
	var req struct {
		Content string `json:"content" binding:"required"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	messageID, _ := strconv.ParseUint(c.Param("message_id"), 10, 32)
	userID, _ := strconv.ParseUint(c.Query("user_id"), 10, 32)

	message, err := h.chatService.EditMessage(c.Request.Context(), uint(messageID), uint(userID), req.Content)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, message)
}

// @Summary Delete a message
// @Description Delete a message (soft delete)
// @Tags messages
// @Param message_id path int true "Message ID"
// @Param user_id query int true "User ID"
// @Success 200 {object} map[string]string
// @Router /api/messages/{message_id} [delete]
func (h *ChatHandler) DeleteMessage(c *gin.Context) {
	messageID, _ := strconv.ParseUint(c.Param("message_id"), 10, 32)
	userID, _ := strconv.ParseUint(c.Query("user_id"), 10, 32)

	if err := h.chatService.DeleteMessage(c.Request.Context(), uint(messageID), uint(userID)); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "Message deleted successfully"})
}

// @Summary Add reaction to message
// @Description Add an emoji reaction to a message
// @Tags messages
// @Accept json
// @Produce json
// @Param message_id path int true "Message ID"
// @Param user_id query int true "User ID"
// @Param request body models.AddReactionRequest true "Reaction data"
// @Success 201 {object} models.MessageReaction
// @Router /api/messages/{message_id}/reactions [post]
func (h *ChatHandler) AddReaction(c *gin.Context) {
	var req models.AddReactionRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	messageID, _ := strconv.ParseUint(c.Param("message_id"), 10, 32)
	userID, _ := strconv.ParseUint(c.Query("user_id"), 10, 32)

	reaction, err := h.chatService.AddReaction(c.Request.Context(), uint(messageID), uint(userID), req.Emoji)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusCreated, reaction)
}

// @Summary Update typing status
// @Description Update user's typing status in a room
// @Tags presence
// @Param room_id path int true "Room ID"
// @Param user_id query int true "User ID"
// @Param is_typing query bool true "Typing status"
// @Success 200 {object} map[string]string
// @Router /api/rooms/{room_id}/typing [post]
func (h *ChatHandler) UpdateTypingStatus(c *gin.Context) {
	roomID, _ := strconv.ParseUint(c.Param("id"), 10, 32)
	userID, _ := strconv.ParseUint(c.Query("user_id"), 10, 32)
	isTyping, _ := strconv.ParseBool(c.Query("is_typing"))

	if err := h.chatService.UpdateTypingStatus(c.Request.Context(), uint(roomID), uint(userID), isTyping); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "Typing status updated"})
}

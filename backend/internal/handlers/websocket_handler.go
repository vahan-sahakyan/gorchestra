package handlers

import (
	"encoding/json"
	"log"
	"net/http"
	"strconv"
	"sync"

	"github.com/gin-gonic/gin"
	"github.com/gorilla/websocket"

	"backend/internal/models"
	"backend/internal/services"
)

var upgrader = websocket.Upgrader{
	CheckOrigin: func(r *http.Request) bool {
		return true // Allow connections from any origin in development
	},
}

type WSClient struct {
	conn   *websocket.Conn
	userID uint
	roomID uint
	send   chan []byte
}

type WSHub struct {
	clients     map[*WSClient]bool
	roomClients map[uint]map[*WSClient]bool
	register    chan *WSClient
	unregister  chan *WSClient
	broadcast   chan []byte
	mu          sync.RWMutex
}

type WebSocketHandler struct {
	hub         *WSHub
	chatService *services.ChatService
}

func NewWebSocketHandler(chatService *services.ChatService) *WebSocketHandler {
	hub := &WSHub{
		clients:     make(map[*WSClient]bool),
		roomClients: make(map[uint]map[*WSClient]bool),
		register:    make(chan *WSClient),
		unregister:  make(chan *WSClient),
		broadcast:   make(chan []byte),
	}

	return &WebSocketHandler{
		hub:         hub,
		chatService: chatService,
	}
}

func (h *WSHub) Run() {
	for {
		select {
		case client := <-h.register:
			h.mu.Lock()
			h.clients[client] = true

			// Add client to room-specific map
			if h.roomClients[client.roomID] == nil {
				h.roomClients[client.roomID] = make(map[*WSClient]bool)
			}
			h.roomClients[client.roomID][client] = true
			h.mu.Unlock()

			log.Printf("User %d connected to room %d", client.userID, client.roomID)

		case client := <-h.unregister:
			h.mu.Lock()
			if _, ok := h.clients[client]; ok {
				delete(h.clients, client)
				delete(h.roomClients[client.roomID], client)
				close(client.send)
			}
			h.mu.Unlock()

			log.Printf("User %d disconnected from room %d", client.userID, client.roomID)

		case message := <-h.broadcast:
			h.mu.RLock()
			for client := range h.clients {
				select {
				case client.send <- message:
				default:
					close(client.send)
					delete(h.clients, client)
					delete(h.roomClients[client.roomID], client)
				}
			}
			h.mu.RUnlock()
		}
	}
}

func (h *WSHub) BroadcastToRoom(roomID uint, message []byte) {
	h.mu.RLock()
	defer h.mu.RUnlock()

	if roomClients, ok := h.roomClients[roomID]; ok {
		for client := range roomClients {
			select {
			case client.send <- message:
			default:
				close(client.send)
				delete(h.clients, client)
				delete(h.roomClients[roomID], client)
			}
		}
	}
}

// @Summary WebSocket connection
// @Description Establish WebSocket connection for real-time chat
// @Tags websocket
// @Param room_id query int true "Room ID"
// @Param user_id query int true "User ID"
// @Router /ws [get]
func (wsHandler *WebSocketHandler) HandleWebSocket(c *gin.Context) {
	roomID, _ := strconv.ParseUint(c.Query("room_id"), 10, 32)
	userID, _ := strconv.ParseUint(c.Query("user_id"), 10, 32)

	if roomID == 0 || userID == 0 {
		c.JSON(http.StatusBadRequest, gin.H{"error": "room_id and user_id are required"})
		return
	}

	conn, err := upgrader.Upgrade(c.Writer, c.Request, nil)
	if err != nil {
		log.Printf("WebSocket upgrade failed: %v", err)
		return
	}

	client := &WSClient{
		conn:   conn,
		userID: uint(userID),
		roomID: uint(roomID),
		send:   make(chan []byte, 256),
	}

	wsHandler.hub.register <- client

	// Start goroutines for reading and writing
	go client.writePump()
	go client.readPump(wsHandler.hub)
}

func (c *WSClient) readPump(hub *WSHub) {
	defer func() {
		hub.unregister <- c
		c.conn.Close()
	}()

	for {
		_, message, err := c.conn.ReadMessage()
		if err != nil {
			if websocket.IsUnexpectedCloseError(err, websocket.CloseGoingAway, websocket.CloseAbnormalClosure) {
				log.Printf("WebSocket error: %v", err)
			}
			break
		}

		// Handle incoming WebSocket messages (like typing indicators)
		var wsMsg models.WSMessage
		if err := json.Unmarshal(message, &wsMsg); err == nil {
			// Broadcast typing indicators to room
			if wsMsg.Event == models.EventUserTyping {
				wsMsg.UserID = c.userID
				wsMsg.RoomID = c.roomID

				if msgBytes, err := json.Marshal(wsMsg); err == nil {
					hub.BroadcastToRoom(c.roomID, msgBytes)
				}
			}
		}
	}
}

func (c *WSClient) writePump() {
	defer c.conn.Close()

	for {
		select {
		case message, ok := <-c.send:
			if !ok {
				c.conn.WriteMessage(websocket.CloseMessage, []byte{})
				return
			}

			if err := c.conn.WriteMessage(websocket.TextMessage, message); err != nil {
				log.Printf("WebSocket write error: %v", err)
				return
			}
		}
	}
}

func (wsHandler *WebSocketHandler) StartHub() {
	go wsHandler.hub.Run()
}

// Broadcast message to room via WebSocket
func (wsHandler *WebSocketHandler) BroadcastToRoom(roomID uint, event models.WSEventType, data interface{}) {
	wsMsg := models.WSMessage{
		Event:  event,
		RoomID: roomID,
		Data:   data,
	}

	if msgBytes, err := json.Marshal(wsMsg); err == nil {
		wsHandler.hub.BroadcastToRoom(roomID, msgBytes)
	}
}

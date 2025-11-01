package main

import (
	"fmt"
	"log"
	"net/http"
	"os"

	"github.com/gin-gonic/gin"
	"github.com/joho/godotenv"
	swaggerFiles "github.com/swaggo/files"
	ginSwagger "github.com/swaggo/gin-swagger"

	_ "backend/docs" // This line is important for swag
	"backend/internal/handlers"
	"backend/internal/models"
	"backend/internal/services"
	"backend/pkg/database"
	"backend/pkg/kafka"
)

// @title           Gorchestra Backend API
// @version         1.0
// @description     A backend service using Gin, PostgreSQL, and Kafka.
// @termsOfService  http://swagger.io/terms/

// @contact.name   API Support
// @contact.url    http://www.swagger.io/support
// @contact.email  support@swagger.io

// @license.name  Apache 2.0
// @license.url   http://www.apache.org/licenses/LICENSE-2.0.html

// @host      localhost:8080
// @BasePath  /api/v1

func main() {
	// Load environment variables for development
	if err := godotenv.Load(".env.development"); err != nil {
		log.Println("No .env.development file found, using system environment variables")
	}

	// Initialize database
	db, err := database.Initialize()
	if err != nil {
		log.Fatal("Failed to initialize database:", err)
	}

	// Initialize Kafka
	kafkaProducer, err := kafka.NewProducer()
	if err != nil {
		log.Fatal("Failed to initialize Kafka producer:", err)
	}
	defer kafkaProducer.Close()

	// Set Gin mode
	if os.Getenv("GIN_MODE") != "debug" {
		gin.SetMode(gin.ReleaseMode)
	}

	// Initialize Gin router
	r := gin.New()
	r.Use(gin.LoggerWithFormatter(func(param gin.LogFormatterParams) string {
		var statusColor, methodColor, resetColor string
		if param.IsOutputColor() {
			statusColor = param.StatusCodeColor()
			methodColor = param.MethodColor()
			resetColor = param.ResetColor()
		}

		return fmt.Sprintf("[GIN] %v |%s %3d %s| %13v | %15s |%s %-7s %s %#v\n%s",
			param.TimeStamp.Format("2006/01/02 - 15:04:05"),
			statusColor, param.StatusCode, resetColor,
			param.Latency,
			param.ClientIP,
			methodColor, param.Method, resetColor,
			param.Path,
			param.ErrorMessage,
		)
	}))
	r.Use(gin.Recovery())

	// CORS middleware
	r.Use(func(c *gin.Context) {
		c.Header("Access-Control-Allow-Origin", "*")
		c.Header("Access-Control-Allow-Methods", "GET, POST, PUT, DELETE, OPTIONS")
		c.Header("Access-Control-Allow-Headers", "Content-Type, Authorization")

		if c.Request.Method == "OPTIONS" {
			c.AbortWithStatus(http.StatusNoContent)
			return
		}

		c.Next()
	})

	// Health check endpoint
	r.GET("/health", func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{"status": "healthy"})
	})

	// Auto-migrate database schema
	err = db.AutoMigrate(
		&models.User{},
		&models.Room{},
		&models.ChatMessage{},
		&models.MessageReaction{},
		&models.UserPresence{},
	)
	if err != nil {
		log.Fatal("Failed to migrate database:", err)
	}

	// Initialize services
	messageService := services.NewMessageService(db, kafkaProducer)
	chatService := services.NewChatService(db, kafkaProducer)

	// Initialize handlers
	messageHandler := handlers.NewMessageHandler(messageService)
	wsHandler := handlers.NewWebSocketHandler(chatService)
	chatHandler := handlers.NewChatHandler(chatService, wsHandler)

	// Start WebSocket hub
	wsHandler.StartHub()

	// WebSocket endpoint
	r.GET("/ws", wsHandler.HandleWebSocket)

	// API routes
	api := r.Group("/api")
	{
		// User routes
		users := api.Group("/users")
		{
			users.POST("/register", chatHandler.RegisterUser)
			users.POST("/login", chatHandler.LoginUser)
			users.POST("/:user_id/logout", chatHandler.LogoutUser)
		}

		// Room routes
		rooms := api.Group("/rooms")
		{
			rooms.POST("", chatHandler.CreateRoom)
			rooms.GET("", chatHandler.GetRooms)
			rooms.GET("/public", chatHandler.GetPublicRooms)
			rooms.GET("/:id", chatHandler.GetRoomByID)
			rooms.POST("/:id/join", chatHandler.JoinRoom)
			rooms.POST("/:id/leave", chatHandler.LeaveRoom)
			rooms.GET("/:id/users", chatHandler.GetRoomUsers)
			rooms.POST("/:id/messages", chatHandler.SendMessage)
			rooms.GET("/:id/messages", chatHandler.GetMessages)
			rooms.POST("/:id/typing", chatHandler.UpdateTypingStatus)
		}

		// Message routes
		messages := api.Group("/messages")
		{
			messages.PUT("/:message_id", chatHandler.EditMessage)
			messages.DELETE("/:message_id", chatHandler.DeleteMessage)
			messages.POST("/:message_id/reactions", chatHandler.AddReaction)
		}

		// Legacy message routes for backward compatibility
		v1 := api.Group("/v1")
		{
			v1.POST("/messages", messageHandler.CreateMessage)
			v1.GET("/messages", messageHandler.GetMessages)
			v1.GET("/messages/:id", messageHandler.GetMessage)
			v1.GET("/messages/topic/:topic", messageHandler.GetMessagesByTopic)
			v1.GET("/messages/stats", messageHandler.GetMessageStats)
		}
	}

	// Swagger documentation
	r.GET("/swagger/*any", ginSwagger.WrapHandler(swaggerFiles.Handler))

	// Start server
	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}

	log.Printf("Server starting on port %s", port)
	log.Printf("Swagger documentation available at: http://localhost:%s/swagger/index.html", port)

	if err := r.Run(":" + port); err != nil {
		log.Fatal("Failed to start server:", err)
	}
}

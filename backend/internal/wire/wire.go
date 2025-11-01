//go:build wireinject

package wire

import (
	"github.com/google/wire"
	"gorm.io/gorm"

	"backend/internal/handlers"
	"backend/internal/services"
	"backend/pkg/database"
	"backend/pkg/kafka"
)

// InitializeApp wires up the application dependencies
func InitializeApp() (*App, error) {
	wire.Build(
		// Database
		database.Initialize,

		// Kafka
		kafka.NewProducer,

		// Services
		services.NewMessageService,

		// Handlers
		handlers.NewMessageHandler,

		// App
		NewApp,
	)
	return &App{}, nil
}

// App represents the application with all dependencies
type App struct {
	DB             *gorm.DB
	KafkaProducer  *kafka.Producer
	MessageService *services.MessageService
	MessageHandler *handlers.MessageHandler
}

// NewApp creates a new application instance
func NewApp(
	db *gorm.DB,
	kafkaProducer *kafka.Producer,
	messageService *services.MessageService,
	messageHandler *handlers.MessageHandler,
) *App {
	return &App{
		DB:             db,
		KafkaProducer:  kafkaProducer,
		MessageService: messageService,
		MessageHandler: messageHandler,
	}
}

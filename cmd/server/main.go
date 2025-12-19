package main

import (
	"fleet-management/internal/api"
	"fleet-management/internal/middleware"
	"fleet-management/internal/queue"
	"fleet-management/internal/services"
	"fleet-management/internal/store"
	"log"
	"time"

	"github.com/gin-gonic/gin"
)

func main() {
	// Initialize store
	deviceStore := store.NewMemoryStore()

	// Initialize MQTT stub
	mqttClient := queue.NewMQTTStub()

	// Initialize services
	deviceService := services.NewDeviceService(deviceStore)
	firmwareService := services.NewFirmwareService(deviceStore)
	telemetryService := services.NewTelemetryService(deviceStore)
	commandService := services.NewCommandService(deviceStore, mqttClient)
	alertEngine := services.NewAlertEngine(deviceStore)

	// Start alert engine background processor
	go alertEngine.StartProcessor(5 * time.Second)

	// Setup router
	router := gin.Default()

	// Apply middleware
	router.Use(middleware.Logger())
	router.Use(middleware.ErrorHandler())

	// Public routes
	router.GET("/health", func(c *gin.Context) {
		c.JSON(200, gin.H{"status": "healthy"})
	})

	// API routes with authentication
	apiGroup := router.Group("/api/v1")
	apiGroup.Use(middleware.APIKeyAuth())
	{
		// Device endpoints
		api.RegisterDeviceRoutes(apiGroup, deviceService)

		// Firmware endpoints
		api.RegisterFirmwareRoutes(apiGroup, firmwareService)

		// Telemetry endpoints
		api.RegisterTelemetryRoutes(apiGroup, telemetryService, alertEngine)

		// Command endpoints
		api.RegisterCommandRoutes(apiGroup, commandService)

		// Alert endpoints
		api.RegisterAlertRoutes(apiGroup, alertEngine)
	}

	// Start server
	log.Println("🚀 IoT Fleet Management Server starting on :8080")
	if err := router.Run(":8080"); err != nil {
		log.Fatal("Failed to start server:", err)
	}
}


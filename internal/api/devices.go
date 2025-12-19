package api

import (
	"fleet-management/internal/models"
	"fleet-management/internal/services"
	"net/http"

	"github.com/gin-gonic/gin"
)

// RegisterDeviceRoutes registers device-related routes
func RegisterDeviceRoutes(router *gin.RouterGroup, deviceService *services.DeviceService) {
	devices := router.Group("/devices")
	{
		devices.POST("/register", registerDevice(deviceService))
		devices.GET("", getAllDevices(deviceService))
		devices.GET("/:id", getDevice(deviceService))
		devices.POST("/:id/heartbeat", deviceHeartbeat(deviceService))
	}
}

// registerDevice handles device registration
func registerDevice(service *services.DeviceService) gin.HandlerFunc {
	return func(c *gin.Context) {
		var req models.DeviceRegistrationRequest
		if err := c.ShouldBindJSON(&req); err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
			return
		}

		device, err := service.RegisterDevice(&req)
		if err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
			return
		}

		c.JSON(http.StatusCreated, device)
	}
}

// getAllDevices retrieves all devices
func getAllDevices(service *services.DeviceService) gin.HandlerFunc {
	return func(c *gin.Context) {
		devices, err := service.GetAllDevices()
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
			return
		}

		c.JSON(http.StatusOK, gin.H{"devices": devices, "count": len(devices)})
	}
}

// getDevice retrieves a specific device
func getDevice(service *services.DeviceService) gin.HandlerFunc {
	return func(c *gin.Context) {
		deviceID := c.Param("id")

		device, err := service.GetDevice(deviceID)
		if err != nil {
			c.JSON(http.StatusNotFound, gin.H{"error": "Device not found"})
			return
		}

		c.JSON(http.StatusOK, device)
	}
}

// deviceHeartbeat handles device heartbeat
func deviceHeartbeat(service *services.DeviceService) gin.HandlerFunc {
	return func(c *gin.Context) {
		deviceID := c.Param("id")

		if err := service.UpdateHeartbeat(deviceID); err != nil {
			c.JSON(http.StatusNotFound, gin.H{"error": err.Error()})
			return
		}

		c.JSON(http.StatusOK, gin.H{
			"message":   "Heartbeat recorded",
			"device_id": deviceID,
		})
	}
}


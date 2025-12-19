package api

import (
	"fleet-management/internal/models"
	"fleet-management/internal/services"
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"
)

// RegisterTelemetryRoutes registers telemetry-related routes
func RegisterTelemetryRoutes(router *gin.RouterGroup, telemetryService *services.TelemetryService, alertEngine *services.AlertEngine) {
	telemetry := router.Group("/telemetry")
	{
		telemetry.POST("/:deviceId", submitTelemetry(telemetryService, alertEngine))
		telemetry.GET("/:deviceId", getTelemetry(telemetryService))
	}
}

// submitTelemetry handles telemetry submission from devices
func submitTelemetry(telemetryService *services.TelemetryService, alertEngine *services.AlertEngine) gin.HandlerFunc {
	return func(c *gin.Context) {
		deviceID := c.Param("deviceId")

		var req models.TelemetrySubmitRequest
		if err := c.ShouldBindJSON(&req); err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
			return
		}

		telemetry, err := telemetryService.SubmitTelemetry(deviceID, &req)
		if err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
			return
		}

		// Evaluate alert rules
		if err := alertEngine.EvaluateTelemetry(telemetry); err != nil {
			// Log error but don't fail the telemetry submission
			c.Error(err)
		}

		c.JSON(http.StatusCreated, telemetry)
	}
}

// getTelemetry retrieves telemetry data for a device
func getTelemetry(service *services.TelemetryService) gin.HandlerFunc {
	return func(c *gin.Context) {
		deviceID := c.Param("deviceId")
		limitStr := c.DefaultQuery("limit", "10")

		limit, err := strconv.Atoi(limitStr)
		if err != nil {
			limit = 10
		}

		telemetry, err := service.GetRecentTelemetry(deviceID, limit)
		if err != nil {
			c.JSON(http.StatusNotFound, gin.H{"error": err.Error()})
			return
		}

		c.JSON(http.StatusOK, gin.H{"telemetry": telemetry, "count": len(telemetry)})
	}
}


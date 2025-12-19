package api

import (
	"fleet-management/internal/models"
	"fleet-management/internal/services"
	"net/http"

	"github.com/gin-gonic/gin"
)

// RegisterAlertRoutes registers alert-related routes
func RegisterAlertRoutes(router *gin.RouterGroup, alertEngine *services.AlertEngine) {
	alerts := router.Group("/alerts")
	{
		alerts.POST("/rules", createAlertRule(alertEngine))
		alerts.GET("/rules", getAllAlertRules(alertEngine))
		alerts.GET("/rules/:id", getAlertRule(alertEngine))
		alerts.DELETE("/rules/:id", deleteAlertRule(alertEngine))
		alerts.GET("", getAlerts(alertEngine))
		alerts.GET("/:id", getAlert(alertEngine))
		alerts.PATCH("/:id", updateAlertStatus(alertEngine))
	}
}

// createAlertRule creates a new alert rule
func createAlertRule(engine *services.AlertEngine) gin.HandlerFunc {
	return func(c *gin.Context) {
		var req models.AlertRuleRequest
		if err := c.ShouldBindJSON(&req); err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
			return
		}

		rule, err := engine.CreateRule(&req)
		if err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
			return
		}

		c.JSON(http.StatusCreated, rule)
	}
}

// getAllAlertRules retrieves all alert rules
func getAllAlertRules(engine *services.AlertEngine) gin.HandlerFunc {
	return func(c *gin.Context) {
		rules, err := engine.GetAllRules()
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
			return
		}

		c.JSON(http.StatusOK, gin.H{"rules": rules, "count": len(rules)})
	}
}

// getAlertRule retrieves a specific alert rule
func getAlertRule(engine *services.AlertEngine) gin.HandlerFunc {
	return func(c *gin.Context) {
		ruleID := c.Param("id")

		rule, err := engine.GetRule(ruleID)
		if err != nil {
			c.JSON(http.StatusNotFound, gin.H{"error": "Alert rule not found"})
			return
		}

		c.JSON(http.StatusOK, rule)
	}
}

// deleteAlertRule deletes an alert rule
func deleteAlertRule(engine *services.AlertEngine) gin.HandlerFunc {
	return func(c *gin.Context) {
		ruleID := c.Param("id")

		if err := engine.DeleteRule(ruleID); err != nil {
			c.JSON(http.StatusNotFound, gin.H{"error": err.Error()})
			return
		}

		c.JSON(http.StatusOK, gin.H{"message": "Alert rule deleted"})
	}
}

// getAlerts retrieves alerts with optional filters
func getAlerts(engine *services.AlertEngine) gin.HandlerFunc {
	return func(c *gin.Context) {
		deviceID := c.Query("device_id")
		status := models.AlertStatus(c.Query("status"))

		alerts, err := engine.GetAlerts(deviceID, status)
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
			return
		}

		c.JSON(http.StatusOK, gin.H{"alerts": alerts, "count": len(alerts)})
	}
}

// getAlert retrieves a specific alert
func getAlert(engine *services.AlertEngine) gin.HandlerFunc {
	return func(c *gin.Context) {
		alertID := c.Param("id")

		alert, err := engine.GetAlert(alertID)
		if err != nil {
			c.JSON(http.StatusNotFound, gin.H{"error": "Alert not found"})
			return
		}

		c.JSON(http.StatusOK, alert)
	}
}

// updateAlertStatus updates an alert's status
func updateAlertStatus(engine *services.AlertEngine) gin.HandlerFunc {
	return func(c *gin.Context) {
		alertID := c.Param("id")

		var req models.AlertUpdateRequest
		if err := c.ShouldBindJSON(&req); err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
			return
		}

		if err := engine.UpdateAlertStatus(alertID, req.Status); err != nil {
			c.JSON(http.StatusNotFound, gin.H{"error": err.Error()})
			return
		}

		c.JSON(http.StatusOK, gin.H{"message": "Alert status updated"})
	}
}


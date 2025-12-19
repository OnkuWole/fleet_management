package api

import (
	"fleet-management/internal/models"
	"fleet-management/internal/services"
	"net/http"

	"github.com/gin-gonic/gin"
)

// RegisterCommandRoutes registers command-related routes
func RegisterCommandRoutes(router *gin.RouterGroup, commandService *services.CommandService) {
	commands := router.Group("/commands")
	{
		commands.POST("/:deviceId", sendCommand(commandService))
		commands.GET("/:deviceId", getDeviceCommands(commandService))
		commands.GET("/status/:commandId", getCommandStatus(commandService))
	}
}

// sendCommand sends a command to a device
func sendCommand(service *services.CommandService) gin.HandlerFunc {
	return func(c *gin.Context) {
		deviceID := c.Param("deviceId")

		var req models.CommandRequest
		if err := c.ShouldBindJSON(&req); err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
			return
		}

		command, err := service.SendCommand(deviceID, &req)
		if err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
			return
		}

		c.JSON(http.StatusCreated, command)
	}
}

// getDeviceCommands retrieves all commands for a device
func getDeviceCommands(service *services.CommandService) gin.HandlerFunc {
	return func(c *gin.Context) {
		deviceID := c.Param("deviceId")

		commands, err := service.GetDeviceCommands(deviceID)
		if err != nil {
			c.JSON(http.StatusNotFound, gin.H{"error": err.Error()})
			return
		}

		c.JSON(http.StatusOK, gin.H{"commands": commands, "count": len(commands)})
	}
}

// getCommandStatus retrieves the status of a specific command
func getCommandStatus(service *services.CommandService) gin.HandlerFunc {
	return func(c *gin.Context) {
		commandID := c.Param("commandId")

		command, err := service.GetCommand(commandID)
		if err != nil {
			c.JSON(http.StatusNotFound, gin.H{"error": "Command not found"})
			return
		}

		c.JSON(http.StatusOK, command)
	}
}


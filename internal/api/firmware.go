package api

import (
	"fleet-management/internal/models"
	"fleet-management/internal/services"
	"net/http"

	"github.com/gin-gonic/gin"
)

// RegisterFirmwareRoutes registers firmware-related routes
func RegisterFirmwareRoutes(router *gin.RouterGroup, firmwareService *services.FirmwareService) {
	firmware := router.Group("/firmware")
	{
		firmware.POST("/upload", uploadFirmware(firmwareService))
		firmware.GET("", getAllFirmware(firmwareService))
		firmware.GET("/:version", getFirmware(firmwareService))
		firmware.POST("/assign/:deviceId", assignFirmware(firmwareService))
		firmware.GET("/check/:deviceId", checkFirmwareUpdate(firmwareService))
	}
}

// uploadFirmware handles firmware upload
func uploadFirmware(service *services.FirmwareService) gin.HandlerFunc {
	return func(c *gin.Context) {
		var req models.FirmwareUploadRequest
		if err := c.ShouldBindJSON(&req); err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
			return
		}

		firmware, err := service.UploadFirmware(&req)
		if err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
			return
		}

		c.JSON(http.StatusCreated, firmware)
	}
}

// getAllFirmware retrieves all firmware versions
func getAllFirmware(service *services.FirmwareService) gin.HandlerFunc {
	return func(c *gin.Context) {
		firmwares, err := service.GetAllFirmware()
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
			return
		}

		c.JSON(http.StatusOK, gin.H{"firmware": firmwares, "count": len(firmwares)})
	}
}

// getFirmware retrieves a specific firmware version
func getFirmware(service *services.FirmwareService) gin.HandlerFunc {
	return func(c *gin.Context) {
		version := c.Param("version")

		firmware, err := service.GetFirmware(version)
		if err != nil {
			c.JSON(http.StatusNotFound, gin.H{"error": "Firmware not found"})
			return
		}

		c.JSON(http.StatusOK, firmware)
	}
}

// assignFirmware assigns firmware to a device
func assignFirmware(service *services.FirmwareService) gin.HandlerFunc {
	return func(c *gin.Context) {
		deviceID := c.Param("deviceId")

		var req models.FirmwareAssignmentRequest
		if err := c.ShouldBindJSON(&req); err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
			return
		}

		if err := service.AssignFirmwareToDevice(deviceID, req.Version); err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
			return
		}

		c.JSON(http.StatusOK, gin.H{
			"message":   "Firmware assigned successfully",
			"device_id": deviceID,
			"version":   req.Version,
		})
	}
}

// checkFirmwareUpdate checks for firmware updates
func checkFirmwareUpdate(service *services.FirmwareService) gin.HandlerFunc {
	return func(c *gin.Context) {
		deviceID := c.Param("deviceId")

		update, err := service.CheckFirmwareUpdate(deviceID)
		if err != nil {
			c.JSON(http.StatusNotFound, gin.H{"error": err.Error()})
			return
		}

		c.JSON(http.StatusOK, update)
	}
}


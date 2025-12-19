package models

import "time"

// Firmware represents firmware metadata
type Firmware struct {
	Version     string    `json:"version"`
	Description string    `json:"description"`
	URL         string    `json:"url"`
	Checksum    string    `json:"checksum"`
	Size        int64     `json:"size"`
	UploadedAt  time.Time `json:"uploaded_at"`
}

// FirmwareUploadRequest represents a request to upload new firmware
type FirmwareUploadRequest struct {
	Version     string `json:"version" binding:"required"`
	Description string `json:"description"`
	URL         string `json:"url" binding:"required"`
	Checksum    string `json:"checksum" binding:"required"`
	Size        int64  `json:"size" binding:"required"`
}

// FirmwareAssignmentRequest assigns firmware to a device
type FirmwareAssignmentRequest struct {
	Version string `json:"version" binding:"required"`
}

// FirmwareUpdateResponse represents the firmware update available for a device
type FirmwareUpdateResponse struct {
	CurrentVersion   string    `json:"current_version"`
	AvailableVersion string    `json:"available_version"`
	UpdateAvailable  bool      `json:"update_available"`
	Firmware         *Firmware `json:"firmware,omitempty"`
}


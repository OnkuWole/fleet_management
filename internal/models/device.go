package models

import "time"

// DeviceStatus represents the current status of a device
type DeviceStatus string

const (
	StatusOnline  DeviceStatus = "online"
	StatusOffline DeviceStatus = "offline"
	StatusUnknown DeviceStatus = "unknown"
)

// Device represents an IoT device in the fleet
type Device struct {
	ID              string       `json:"id"`
	Model           string       `json:"model"`
	FirmwareVersion string       `json:"firmware_version"`
	Status          DeviceStatus `json:"status"`
	LastSeen        time.Time    `json:"last_seen"`
	RegisteredAt    time.Time    `json:"registered_at"`
	Metadata        map[string]string `json:"metadata,omitempty"`
}

// DeviceRegistrationRequest represents a request to register a new device
type DeviceRegistrationRequest struct {
	DeviceID        string            `json:"device_id" binding:"required"`
	Model           string            `json:"model" binding:"required"`
	FirmwareVersion string            `json:"firmware_version" binding:"required"`
	Metadata        map[string]string `json:"metadata"`
}

// HeartbeatRequest represents a device heartbeat
type HeartbeatRequest struct {
	Timestamp time.Time `json:"timestamp"`
}


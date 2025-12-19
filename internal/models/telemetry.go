package models

import "time"

// TelemetryData represents sensor data from a device
type TelemetryData struct {
	DeviceID       string    `json:"device_id"`
	Temperature    float64   `json:"temperature"`
	Battery        float64   `json:"battery"`
	SignalStrength int       `json:"signal_strength"`
	Timestamp      time.Time `json:"timestamp"`
}

// TelemetrySubmitRequest represents a telemetry submission
type TelemetrySubmitRequest struct {
	Temperature    float64 `json:"temperature" binding:"required"`
	Battery        float64 `json:"battery" binding:"required,min=0,max=100"`
	SignalStrength int     `json:"signal_strength" binding:"required"`
}


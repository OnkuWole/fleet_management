package services

import (
	"fleet-management/internal/models"
	"fleet-management/internal/store"
	"fmt"
	"time"
)

// TelemetryService handles telemetry data operations
type TelemetryService struct {
	store *store.MemoryStore
}

// NewTelemetryService creates a new telemetry service
func NewTelemetryService(store *store.MemoryStore) *TelemetryService {
	return &TelemetryService{store: store}
}

// SubmitTelemetry stores telemetry data from a device
func (s *TelemetryService) SubmitTelemetry(deviceID string, req *models.TelemetrySubmitRequest) (*models.TelemetryData, error) {
	// Verify device exists
	if !s.store.DeviceExists(deviceID) {
		return nil, fmt.Errorf("device not found")
	}

	telemetry := &models.TelemetryData{
		DeviceID:       deviceID,
		Temperature:    req.Temperature,
		Battery:        req.Battery,
		SignalStrength: req.SignalStrength,
		Timestamp:      time.Now(),
	}

	if err := s.store.SaveTelemetry(telemetry); err != nil {
		return nil, fmt.Errorf("failed to save telemetry: %w", err)
	}

	return telemetry, nil
}

// GetRecentTelemetry retrieves recent telemetry data for a device
func (s *TelemetryService) GetRecentTelemetry(deviceID string, limit int) ([]*models.TelemetryData, error) {
	if !s.store.DeviceExists(deviceID) {
		return nil, fmt.Errorf("device not found")
	}

	if limit <= 0 {
		limit = 10
	}

	return s.store.GetRecentTelemetry(deviceID, limit)
}

// GetAllTelemetry retrieves all telemetry data for a device
func (s *TelemetryService) GetAllTelemetry(deviceID string) ([]*models.TelemetryData, error) {
	if !s.store.DeviceExists(deviceID) {
		return nil, fmt.Errorf("device not found")
	}

	return s.store.GetAllTelemetry(deviceID)
}


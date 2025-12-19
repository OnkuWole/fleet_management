package services

import (
	"fleet-management/internal/models"
	"fleet-management/internal/store"
	"fleet-management/internal/utils"
	"fmt"
	"time"
)

// DeviceService handles device-related business logic
type DeviceService struct {
	store *store.MemoryStore
}

// NewDeviceService creates a new device service
func NewDeviceService(store *store.MemoryStore) *DeviceService {
	return &DeviceService{store: store}
}

// RegisterDevice registers a new device in the fleet
func (s *DeviceService) RegisterDevice(req *models.DeviceRegistrationRequest) (*models.Device, error) {
	// Check if device already exists
	if s.store.DeviceExists(req.DeviceID) {
		return nil, fmt.Errorf("device already registered")
	}

	now := time.Now()
	device := &models.Device{
		ID:              req.DeviceID,
		Model:           req.Model,
		FirmwareVersion: req.FirmwareVersion,
		Status:          models.StatusOnline,
		LastSeen:        now,
		RegisteredAt:    now,
		Metadata:        req.Metadata,
	}

	if err := s.store.SaveDevice(device); err != nil {
		return nil, fmt.Errorf("failed to save device: %w", err)
	}

	return device, nil
}

// GetDevice retrieves a device by ID
func (s *DeviceService) GetDevice(id string) (*models.Device, error) {
	return s.store.GetDevice(id)
}

// GetAllDevices retrieves all registered devices
func (s *DeviceService) GetAllDevices() ([]*models.Device, error) {
	return s.store.GetAllDevices()
}

// UpdateHeartbeat updates the device's last seen timestamp and status
func (s *DeviceService) UpdateHeartbeat(id string) error {
	device, err := s.store.GetDevice(id)
	if err != nil {
		return fmt.Errorf("device not found: %w", err)
	}

	now := time.Now()
	return s.store.UpdateDeviceStatus(device.ID, models.StatusOnline, now)
}

// UpdateDeviceStatus updates device online/offline status based on last seen
func (s *DeviceService) UpdateDeviceStatus() error {
	devices, err := s.store.GetAllDevices()
	if err != nil {
		return err
	}

	threshold := utils.GetOnlineThreshold()
	for _, device := range devices {
		var newStatus models.DeviceStatus
		if utils.IsDeviceOnline(device.LastSeen, threshold) {
			newStatus = models.StatusOnline
		} else {
			newStatus = models.StatusOffline
		}

		if device.Status != newStatus {
			s.store.UpdateDeviceStatus(device.ID, newStatus, device.LastSeen)
		}
	}

	return nil
}


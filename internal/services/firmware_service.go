package services

import (
	"fleet-management/internal/models"
	"fleet-management/internal/store"
	"fmt"
	"time"
)

// FirmwareService handles firmware-related operations
type FirmwareService struct {
	store *store.MemoryStore
}

// NewFirmwareService creates a new firmware service
func NewFirmwareService(store *store.MemoryStore) *FirmwareService {
	return &FirmwareService{store: store}
}

// UploadFirmware registers new firmware metadata
func (s *FirmwareService) UploadFirmware(req *models.FirmwareUploadRequest) (*models.Firmware, error) {
	if s.store.FirmwareExists(req.Version) {
		return nil, fmt.Errorf("firmware version already exists")
	}

	firmware := &models.Firmware{
		Version:     req.Version,
		Description: req.Description,
		URL:         req.URL,
		Checksum:    req.Checksum,
		Size:        req.Size,
		UploadedAt:  time.Now(),
	}

	if err := s.store.SaveFirmware(firmware); err != nil {
		return nil, fmt.Errorf("failed to save firmware: %w", err)
	}

	return firmware, nil
}

// GetFirmware retrieves firmware by version
func (s *FirmwareService) GetFirmware(version string) (*models.Firmware, error) {
	return s.store.GetFirmware(version)
}

// GetAllFirmware retrieves all firmware versions
func (s *FirmwareService) GetAllFirmware() ([]*models.Firmware, error) {
	return s.store.GetAllFirmware()
}

// AssignFirmwareToDevice assigns a firmware version to a device
func (s *FirmwareService) AssignFirmwareToDevice(deviceID string, version string) error {
	// Verify firmware exists
	if !s.store.FirmwareExists(version) {
		return fmt.Errorf("firmware version not found")
	}

	// Verify device exists
	if !s.store.DeviceExists(deviceID) {
		return fmt.Errorf("device not found")
	}

	return s.store.UpdateDeviceFirmware(deviceID, version)
}

// CheckFirmwareUpdate checks if a firmware update is available for a device
func (s *FirmwareService) CheckFirmwareUpdate(deviceID string) (*models.FirmwareUpdateResponse, error) {
	device, err := s.store.GetDevice(deviceID)
	if err != nil {
		return nil, fmt.Errorf("device not found: %w", err)
	}

	// Get all firmware and find the latest version
	// In a real system, you'd implement proper version comparison
	allFirmware, err := s.store.GetAllFirmware()
	if err != nil {
		return nil, err
	}

	if len(allFirmware) == 0 {
		return &models.FirmwareUpdateResponse{
			CurrentVersion:   device.FirmwareVersion,
			AvailableVersion: device.FirmwareVersion,
			UpdateAvailable:  false,
		}, nil
	}

	// Find the latest firmware (simplified - just use the last one)
	latestFirmware := allFirmware[len(allFirmware)-1]

	updateAvailable := latestFirmware.Version != device.FirmwareVersion

	response := &models.FirmwareUpdateResponse{
		CurrentVersion:   device.FirmwareVersion,
		AvailableVersion: latestFirmware.Version,
		UpdateAvailable:  updateAvailable,
	}

	if updateAvailable {
		response.Firmware = latestFirmware
	}

	return response, nil
}


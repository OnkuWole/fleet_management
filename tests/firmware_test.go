package tests

import (
	"fleet-management/internal/models"
	"fleet-management/internal/services"
	"fleet-management/internal/store"
	"testing"
)

func TestFirmwareUpload(t *testing.T) {
	// Setup
	memStore := store.NewMemoryStore()
	firmwareService := services.NewFirmwareService(memStore)

	// Upload firmware
	req := &models.FirmwareUploadRequest{
		Version:     "2.0.0",
		Description: "Major update with new features",
		URL:         "https://firmware.example.com/v2.0.0.bin",
		Checksum:    "sha256:abc123def456",
		Size:        2048576,
	}

	firmware, err := firmwareService.UploadFirmware(req)
	if err != nil {
		t.Fatalf("Failed to upload firmware: %v", err)
	}

	if firmware.Version != req.Version {
		t.Errorf("Expected version %s, got %s", req.Version, firmware.Version)
	}

	if firmware.URL != req.URL {
		t.Errorf("Expected URL %s, got %s", req.URL, firmware.URL)
	}
}

func TestDuplicateFirmwareUpload(t *testing.T) {
	// Setup
	memStore := store.NewMemoryStore()
	firmwareService := services.NewFirmwareService(memStore)

	// Upload firmware first time
	req := &models.FirmwareUploadRequest{
		Version:     "1.5.0",
		Description: "Update",
		URL:         "https://firmware.example.com/v1.5.0.bin",
		Checksum:    "sha256:xyz789",
		Size:        1024000,
	}

	_, err := firmwareService.UploadFirmware(req)
	if err != nil {
		t.Fatalf("Failed to upload firmware: %v", err)
	}

	// Try to upload same version again
	_, err = firmwareService.UploadFirmware(req)
	if err == nil {
		t.Error("Expected error for duplicate firmware version, got nil")
	}
}

func TestAssignFirmwareToDevice(t *testing.T) {
	// Setup
	memStore := store.NewMemoryStore()
	deviceService := services.NewDeviceService(memStore)
	firmwareService := services.NewFirmwareService(memStore)

	// Register device
	deviceReq := &models.DeviceRegistrationRequest{
		DeviceID:        "device-firmware-001",
		Model:           "IoT-Gateway",
		FirmwareVersion: "1.0.0",
	}
	_, err := deviceService.RegisterDevice(deviceReq)
	if err != nil {
		t.Fatalf("Failed to register device: %v", err)
	}

	// Upload firmware
	firmwareReq := &models.FirmwareUploadRequest{
		Version:     "2.0.0",
		Description: "New version",
		URL:         "https://firmware.example.com/v2.0.0.bin",
		Checksum:    "sha256:abc123",
		Size:        2000000,
	}
	_, err = firmwareService.UploadFirmware(firmwareReq)
	if err != nil {
		t.Fatalf("Failed to upload firmware: %v", err)
	}

	// Assign firmware to device
	err = firmwareService.AssignFirmwareToDevice("device-firmware-001", "2.0.0")
	if err != nil {
		t.Fatalf("Failed to assign firmware: %v", err)
	}

	// Verify device firmware was updated
	device, err := deviceService.GetDevice("device-firmware-001")
	if err != nil {
		t.Fatalf("Failed to get device: %v", err)
	}

	if device.FirmwareVersion != "2.0.0" {
		t.Errorf("Expected firmware version 2.0.0, got %s", device.FirmwareVersion)
	}
}

func TestCheckFirmwareUpdate(t *testing.T) {
	// Setup
	memStore := store.NewMemoryStore()
	deviceService := services.NewDeviceService(memStore)
	firmwareService := services.NewFirmwareService(memStore)

	// Register device with old firmware
	deviceReq := &models.DeviceRegistrationRequest{
		DeviceID:        "device-firmware-002",
		Model:           "IoT-Gateway",
		FirmwareVersion: "1.0.0",
	}
	_, err := deviceService.RegisterDevice(deviceReq)
	if err != nil {
		t.Fatalf("Failed to register device: %v", err)
	}

	// Upload newer firmware
	firmwareReq := &models.FirmwareUploadRequest{
		Version:     "2.5.0",
		Description: "Latest version",
		URL:         "https://firmware.example.com/v2.5.0.bin",
		Checksum:    "sha256:latest123",
		Size:        2500000,
	}
	_, err = firmwareService.UploadFirmware(firmwareReq)
	if err != nil {
		t.Fatalf("Failed to upload firmware: %v", err)
	}

	// Check for firmware update
	update, err := firmwareService.CheckFirmwareUpdate("device-firmware-002")
	if err != nil {
		t.Fatalf("Failed to check firmware update: %v", err)
	}

	if !update.UpdateAvailable {
		t.Error("Expected update to be available")
	}

	if update.CurrentVersion != "1.0.0" {
		t.Errorf("Expected current version 1.0.0, got %s", update.CurrentVersion)
	}

	if update.AvailableVersion != "2.5.0" {
		t.Errorf("Expected available version 2.5.0, got %s", update.AvailableVersion)
	}

	if update.Firmware == nil {
		t.Error("Expected firmware details to be included")
	}
}


package tests

import (
	"fleet-management/internal/models"
	"fleet-management/internal/services"
	"fleet-management/internal/store"
	"testing"
)

func TestDeviceRegistration(t *testing.T) {
	// Setup
	memStore := store.NewMemoryStore()
	deviceService := services.NewDeviceService(memStore)

	// Test successful registration
	req := &models.DeviceRegistrationRequest{
		DeviceID:        "device-001",
		Model:           "IoT-Gateway-Pro",
		FirmwareVersion: "1.0.0",
		Metadata: map[string]string{
			"location": "warehouse-a",
		},
	}

	device, err := deviceService.RegisterDevice(req)
	if err != nil {
		t.Fatalf("Failed to register device: %v", err)
	}

	if device.ID != req.DeviceID {
		t.Errorf("Expected device ID %s, got %s", req.DeviceID, device.ID)
	}

	if device.Model != req.Model {
		t.Errorf("Expected model %s, got %s", req.Model, device.Model)
	}

	if device.Status != models.StatusOnline {
		t.Errorf("Expected status %s, got %s", models.StatusOnline, device.Status)
	}
}

func TestDuplicateDeviceRegistration(t *testing.T) {
	// Setup
	memStore := store.NewMemoryStore()
	deviceService := services.NewDeviceService(memStore)

	// Register device first time
	req := &models.DeviceRegistrationRequest{
		DeviceID:        "device-002",
		Model:           "IoT-Sensor",
		FirmwareVersion: "1.0.0",
	}

	_, err := deviceService.RegisterDevice(req)
	if err != nil {
		t.Fatalf("Failed to register device: %v", err)
	}

	// Try to register same device again
	_, err = deviceService.RegisterDevice(req)
	if err == nil {
		t.Error("Expected error for duplicate registration, got nil")
	}
}

func TestDeviceHeartbeat(t *testing.T) {
	// Setup
	memStore := store.NewMemoryStore()
	deviceService := services.NewDeviceService(memStore)

	// Register a device
	req := &models.DeviceRegistrationRequest{
		DeviceID:        "device-003",
		Model:           "IoT-Gateway",
		FirmwareVersion: "1.0.0",
	}

	device, err := deviceService.RegisterDevice(req)
	if err != nil {
		t.Fatalf("Failed to register device: %v", err)
	}

	originalLastSeen := device.LastSeen

	// Update heartbeat
	err = deviceService.UpdateHeartbeat(device.ID)
	if err != nil {
		t.Fatalf("Failed to update heartbeat: %v", err)
	}

	// Verify last seen was updated
	updatedDevice, err := deviceService.GetDevice(device.ID)
	if err != nil {
		t.Fatalf("Failed to get device: %v", err)
	}

	if !updatedDevice.LastSeen.After(originalLastSeen) {
		t.Error("Expected last seen to be updated")
	}
}

func TestGetAllDevices(t *testing.T) {
	// Setup
	memStore := store.NewMemoryStore()
	deviceService := services.NewDeviceService(memStore)

	// Register multiple devices
	devices := []string{"device-101", "device-102", "device-103"}
	for _, deviceID := range devices {
		req := &models.DeviceRegistrationRequest{
			DeviceID:        deviceID,
			Model:           "IoT-Device",
			FirmwareVersion: "1.0.0",
		}
		_, err := deviceService.RegisterDevice(req)
		if err != nil {
			t.Fatalf("Failed to register device %s: %v", deviceID, err)
		}
	}

	// Get all devices
	allDevices, err := deviceService.GetAllDevices()
	if err != nil {
		t.Fatalf("Failed to get all devices: %v", err)
	}

	if len(allDevices) != len(devices) {
		t.Errorf("Expected %d devices, got %d", len(devices), len(allDevices))
	}
}


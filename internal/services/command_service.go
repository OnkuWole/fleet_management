package services

import (
	"fleet-management/internal/models"
	"fleet-management/internal/queue"
	"fleet-management/internal/store"
	"fleet-management/internal/utils"
	"fmt"
	"time"
)

// CommandService handles command operations
type CommandService struct {
	store      *store.MemoryStore
	mqttClient *queue.MQTTStub
}

// NewCommandService creates a new command service
func NewCommandService(store *store.MemoryStore, mqttClient *queue.MQTTStub) *CommandService {
	return &CommandService{
		store:      store,
		mqttClient: mqttClient,
	}
}

// SendCommand sends a command to a device via MQTT
func (s *CommandService) SendCommand(deviceID string, req *models.CommandRequest) (*models.Command, error) {
	// Verify device exists
	if !s.store.DeviceExists(deviceID) {
		return nil, fmt.Errorf("device not found")
	}

	command := &models.Command{
		ID:        utils.GenerateID(),
		DeviceID:  deviceID,
		Type:      req.Type,
		Payload:   req.Payload,
		Status:    models.CommandPending,
		CreatedAt: time.Now(),
	}

	// Save command
	if err := s.store.SaveCommand(command); err != nil {
		return nil, fmt.Errorf("failed to save command: %w", err)
	}

	// Send via MQTT
	if err := s.mqttClient.PublishCommand(deviceID, req.Type, req.Payload); err != nil {
		s.store.UpdateCommandStatus(command.ID, models.CommandFailed)
		return nil, fmt.Errorf("failed to send command: %w", err)
	}

	// Update status to sent
	s.store.UpdateCommandStatus(command.ID, models.CommandSent)

	return command, nil
}

// GetCommand retrieves a command by ID
func (s *CommandService) GetCommand(id string) (*models.Command, error) {
	return s.store.GetCommand(id)
}

// GetDeviceCommands retrieves all commands for a device
func (s *CommandService) GetDeviceCommands(deviceID string) ([]*models.Command, error) {
	if !s.store.DeviceExists(deviceID) {
		return nil, fmt.Errorf("device not found")
	}

	return s.store.GetDeviceCommands(deviceID)
}


package store

import (
	"fleet-management/internal/models"
	"fmt"
	"sync"
	"time"
)

// MemoryStore provides in-memory storage for all entities
type MemoryStore struct {
	devices     map[string]*models.Device
	firmware    map[string]*models.Firmware
	telemetry   map[string][]*models.TelemetryData
	commands    map[string]*models.Command
	alerts      map[string]*models.Alert
	alertRules  map[string]*models.AlertRule
	deviceMutex sync.RWMutex
	firmwareMutex sync.RWMutex
	telemetryMutex sync.RWMutex
	commandMutex sync.RWMutex
	alertMutex sync.RWMutex
	ruleMutex sync.RWMutex
}

// NewMemoryStore creates a new in-memory store
func NewMemoryStore() *MemoryStore {
	return &MemoryStore{
		devices:    make(map[string]*models.Device),
		firmware:   make(map[string]*models.Firmware),
		telemetry:  make(map[string][]*models.TelemetryData),
		commands:   make(map[string]*models.Command),
		alerts:     make(map[string]*models.Alert),
		alertRules: make(map[string]*models.AlertRule),
	}
}

// Device Operations

func (s *MemoryStore) SaveDevice(device *models.Device) error {
	s.deviceMutex.Lock()
	defer s.deviceMutex.Unlock()
	s.devices[device.ID] = device
	return nil
}

func (s *MemoryStore) GetDevice(id string) (*models.Device, error) {
	s.deviceMutex.RLock()
	defer s.deviceMutex.RUnlock()
	device, exists := s.devices[id]
	if !exists {
		return nil, fmt.Errorf("device not found")
	}
	return device, nil
}

func (s *MemoryStore) GetAllDevices() ([]*models.Device, error) {
	s.deviceMutex.RLock()
	defer s.deviceMutex.RUnlock()
	devices := make([]*models.Device, 0, len(s.devices))
	for _, device := range s.devices {
		devices = append(devices, device)
	}
	return devices, nil
}

func (s *MemoryStore) DeviceExists(id string) bool {
	s.deviceMutex.RLock()
	defer s.deviceMutex.RUnlock()
	_, exists := s.devices[id]
	return exists
}

func (s *MemoryStore) UpdateDeviceStatus(id string, status models.DeviceStatus, lastSeen time.Time) error {
	s.deviceMutex.Lock()
	defer s.deviceMutex.Unlock()
	device, exists := s.devices[id]
	if !exists {
		return fmt.Errorf("device not found")
	}
	device.Status = status
	device.LastSeen = lastSeen
	return nil
}

func (s *MemoryStore) UpdateDeviceFirmware(id string, version string) error {
	s.deviceMutex.Lock()
	defer s.deviceMutex.Unlock()
	device, exists := s.devices[id]
	if !exists {
		return fmt.Errorf("device not found")
	}
	device.FirmwareVersion = version
	return nil
}

// Firmware Operations

func (s *MemoryStore) SaveFirmware(firmware *models.Firmware) error {
	s.firmwareMutex.Lock()
	defer s.firmwareMutex.Unlock()
	s.firmware[firmware.Version] = firmware
	return nil
}

func (s *MemoryStore) GetFirmware(version string) (*models.Firmware, error) {
	s.firmwareMutex.RLock()
	defer s.firmwareMutex.RUnlock()
	firmware, exists := s.firmware[version]
	if !exists {
		return nil, fmt.Errorf("firmware not found")
	}
	return firmware, nil
}

func (s *MemoryStore) GetAllFirmware() ([]*models.Firmware, error) {
	s.firmwareMutex.RLock()
	defer s.firmwareMutex.RUnlock()
	firmwares := make([]*models.Firmware, 0, len(s.firmware))
	for _, firmware := range s.firmware {
		firmwares = append(firmwares, firmware)
	}
	return firmwares, nil
}

func (s *MemoryStore) FirmwareExists(version string) bool {
	s.firmwareMutex.RLock()
	defer s.firmwareMutex.RUnlock()
	_, exists := s.firmware[version]
	return exists
}

// Telemetry Operations

func (s *MemoryStore) SaveTelemetry(data *models.TelemetryData) error {
	s.telemetryMutex.Lock()
	defer s.telemetryMutex.Unlock()
	s.telemetry[data.DeviceID] = append(s.telemetry[data.DeviceID], data)
	return nil
}

func (s *MemoryStore) GetRecentTelemetry(deviceID string, limit int) ([]*models.TelemetryData, error) {
	s.telemetryMutex.RLock()
	defer s.telemetryMutex.RUnlock()
	allData := s.telemetry[deviceID]
	if len(allData) == 0 {
		return []*models.TelemetryData{}, nil
	}
	start := len(allData) - limit
	if start < 0 {
		start = 0
	}
	return allData[start:], nil
}

func (s *MemoryStore) GetAllTelemetry(deviceID string) ([]*models.TelemetryData, error) {
	s.telemetryMutex.RLock()
	defer s.telemetryMutex.RUnlock()
	data := s.telemetry[deviceID]
	if data == nil {
		return []*models.TelemetryData{}, nil
	}
	return data, nil
}

// Command Operations

func (s *MemoryStore) SaveCommand(command *models.Command) error {
	s.commandMutex.Lock()
	defer s.commandMutex.Unlock()
	s.commands[command.ID] = command
	return nil
}

func (s *MemoryStore) GetCommand(id string) (*models.Command, error) {
	s.commandMutex.RLock()
	defer s.commandMutex.RUnlock()
	command, exists := s.commands[id]
	if !exists {
		return nil, fmt.Errorf("command not found")
	}
	return command, nil
}

func (s *MemoryStore) GetDeviceCommands(deviceID string) ([]*models.Command, error) {
	s.commandMutex.RLock()
	defer s.commandMutex.RUnlock()
	commands := make([]*models.Command, 0)
	for _, cmd := range s.commands {
		if cmd.DeviceID == deviceID {
			commands = append(commands, cmd)
		}
	}
	return commands, nil
}

func (s *MemoryStore) UpdateCommandStatus(id string, status models.CommandStatus) error {
	s.commandMutex.Lock()
	defer s.commandMutex.Unlock()
	command, exists := s.commands[id]
	if !exists {
		return fmt.Errorf("command not found")
	}
	command.Status = status
	if status == models.CommandSent {
		now := time.Now()
		command.SentAt = &now
	}
	return nil
}

// Alert Operations

func (s *MemoryStore) SaveAlert(alert *models.Alert) error {
	s.alertMutex.Lock()
	defer s.alertMutex.Unlock()
	s.alerts[alert.ID] = alert
	return nil
}

func (s *MemoryStore) GetAlert(id string) (*models.Alert, error) {
	s.alertMutex.RLock()
	defer s.alertMutex.RUnlock()
	alert, exists := s.alerts[id]
	if !exists {
		return nil, fmt.Errorf("alert not found")
	}
	return alert, nil
}

func (s *MemoryStore) GetAlerts(deviceID string, status models.AlertStatus) ([]*models.Alert, error) {
	s.alertMutex.RLock()
	defer s.alertMutex.RUnlock()
	alerts := make([]*models.Alert, 0)
	for _, alert := range s.alerts {
		if (deviceID == "" || alert.DeviceID == deviceID) &&
			(status == "" || alert.Status == status) {
			alerts = append(alerts, alert)
		}
	}
	return alerts, nil
}

func (s *MemoryStore) UpdateAlertStatus(id string, status models.AlertStatus) error {
	s.alertMutex.Lock()
	defer s.alertMutex.Unlock()
	alert, exists := s.alerts[id]
	if !exists {
		return fmt.Errorf("alert not found")
	}
	alert.Status = status
	alert.UpdatedAt = time.Now()
	return nil
}

// Alert Rule Operations

func (s *MemoryStore) SaveAlertRule(rule *models.AlertRule) error {
	s.ruleMutex.Lock()
	defer s.ruleMutex.Unlock()
	s.alertRules[rule.ID] = rule
	return nil
}

func (s *MemoryStore) GetAlertRule(id string) (*models.AlertRule, error) {
	s.ruleMutex.RLock()
	defer s.ruleMutex.RUnlock()
	rule, exists := s.alertRules[id]
	if !exists {
		return nil, fmt.Errorf("alert rule not found")
	}
	return rule, nil
}

func (s *MemoryStore) GetAllAlertRules() ([]*models.AlertRule, error) {
	s.ruleMutex.RLock()
	defer s.ruleMutex.RUnlock()
	rules := make([]*models.AlertRule, 0, len(s.alertRules))
	for _, rule := range s.alertRules {
		rules = append(rules, rule)
	}
	return rules, nil
}

func (s *MemoryStore) DeleteAlertRule(id string) error {
	s.ruleMutex.Lock()
	defer s.ruleMutex.Unlock()
	if _, exists := s.alertRules[id]; !exists {
		return fmt.Errorf("alert rule not found")
	}
	delete(s.alertRules, id)
	return nil
}


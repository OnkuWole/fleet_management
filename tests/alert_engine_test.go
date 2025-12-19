package tests

import (
	"fleet-management/internal/models"
	"fleet-management/internal/services"
	"fleet-management/internal/store"
	"testing"
)

func TestCreateAlertRule(t *testing.T) {
	// Setup
	memStore := store.NewMemoryStore()
	alertEngine := services.NewAlertEngine(memStore)

	// Create alert rule
	req := &models.AlertRuleRequest{
		Name:      "High Temperature Alert",
		Metric:    "temperature",
		Operator:  ">",
		Threshold: 80.0,
		Severity:  models.SeverityHigh,
	}

	rule, err := alertEngine.CreateRule(req)
	if err != nil {
		t.Fatalf("Failed to create alert rule: %v", err)
	}

	if rule.Name != req.Name {
		t.Errorf("Expected rule name %s, got %s", req.Name, rule.Name)
	}

	if rule.Metric != req.Metric {
		t.Errorf("Expected metric %s, got %s", req.Metric, rule.Metric)
	}

	if rule.Threshold != req.Threshold {
		t.Errorf("Expected threshold %.2f, got %.2f", req.Threshold, rule.Threshold)
	}

	if !rule.Enabled {
		t.Error("Expected rule to be enabled by default")
	}
}

func TestInvalidAlertRuleMetric(t *testing.T) {
	// Setup
	memStore := store.NewMemoryStore()
	alertEngine := services.NewAlertEngine(memStore)

	// Try to create rule with invalid metric
	req := &models.AlertRuleRequest{
		Name:      "Invalid Metric Rule",
		Metric:    "invalid_metric",
		Operator:  ">",
		Threshold: 50.0,
		Severity:  models.SeverityMedium,
	}

	_, err := alertEngine.CreateRule(req)
	if err == nil {
		t.Error("Expected error for invalid metric, got nil")
	}
}

func TestInvalidAlertRuleOperator(t *testing.T) {
	// Setup
	memStore := store.NewMemoryStore()
	alertEngine := services.NewAlertEngine(memStore)

	// Try to create rule with invalid operator
	req := &models.AlertRuleRequest{
		Name:      "Invalid Operator Rule",
		Metric:    "temperature",
		Operator:  "!=",
		Threshold: 50.0,
		Severity:  models.SeverityMedium,
	}

	_, err := alertEngine.CreateRule(req)
	if err == nil {
		t.Error("Expected error for invalid operator, got nil")
	}
}

func TestAlertGeneration(t *testing.T) {
	// Setup
	memStore := store.NewMemoryStore()
	alertEngine := services.NewAlertEngine(memStore)
	deviceService := services.NewDeviceService(memStore)

	// Register a device first
	deviceReq := &models.DeviceRegistrationRequest{
		DeviceID:        "device-alert-001",
		Model:           "IoT-Sensor",
		FirmwareVersion: "1.0.0",
	}
	_, err := deviceService.RegisterDevice(deviceReq)
	if err != nil {
		t.Fatalf("Failed to register device: %v", err)
	}

	// Create alert rule for high temperature
	ruleReq := &models.AlertRuleRequest{
		Name:      "High Temperature Alert",
		Metric:    "temperature",
		Operator:  ">",
		Threshold: 75.0,
		Severity:  models.SeverityCritical,
	}
	rule, err := alertEngine.CreateRule(ruleReq)
	if err != nil {
		t.Fatalf("Failed to create alert rule: %v", err)
	}

	// Create telemetry data that should trigger the alert
	telemetry := &models.TelemetryData{
		DeviceID:       "device-alert-001",
		Temperature:    85.0,
		Battery:        75.0,
		SignalStrength: -50,
	}

	// Evaluate telemetry against rules
	err = alertEngine.EvaluateTelemetry(telemetry)
	if err != nil {
		t.Fatalf("Failed to evaluate telemetry: %v", err)
	}

	// Check if alert was generated
	alerts, err := alertEngine.GetAlerts("device-alert-001", "")
	if err != nil {
		t.Fatalf("Failed to get alerts: %v", err)
	}

	if len(alerts) == 0 {
		t.Fatal("Expected at least one alert to be generated")
	}

	alert := alerts[0]
	if alert.RuleID != rule.ID {
		t.Errorf("Expected alert rule ID %s, got %s", rule.ID, alert.RuleID)
	}

	if alert.Severity != models.SeverityCritical {
		t.Errorf("Expected severity %s, got %s", models.SeverityCritical, alert.Severity)
	}

	if alert.Status != models.AlertActive {
		t.Errorf("Expected status %s, got %s", models.AlertActive, alert.Status)
	}
}

func TestAlertNotTriggered(t *testing.T) {
	// Setup
	memStore := store.NewMemoryStore()
	alertEngine := services.NewAlertEngine(memStore)
	deviceService := services.NewDeviceService(memStore)

	// Register a device
	deviceReq := &models.DeviceRegistrationRequest{
		DeviceID:        "device-alert-002",
		Model:           "IoT-Sensor",
		FirmwareVersion: "1.0.0",
	}
	_, err := deviceService.RegisterDevice(deviceReq)
	if err != nil {
		t.Fatalf("Failed to register device: %v", err)
	}

	// Create alert rule for low battery
	ruleReq := &models.AlertRuleRequest{
		Name:      "Low Battery Alert",
		Metric:    "battery",
		Operator:  "<",
		Threshold: 20.0,
		Severity:  models.SeverityMedium,
	}
	_, err = alertEngine.CreateRule(ruleReq)
	if err != nil {
		t.Fatalf("Failed to create alert rule: %v", err)
	}

	// Create telemetry data that should NOT trigger the alert
	telemetry := &models.TelemetryData{
		DeviceID:       "device-alert-002",
		Temperature:    25.0,
		Battery:        75.0, // Above threshold
		SignalStrength: -50,
	}

	// Evaluate telemetry
	err = alertEngine.EvaluateTelemetry(telemetry)
	if err != nil {
		t.Fatalf("Failed to evaluate telemetry: %v", err)
	}

	// Check that no alert was generated
	alerts, err := alertEngine.GetAlerts("device-alert-002", "")
	if err != nil {
		t.Fatalf("Failed to get alerts: %v", err)
	}

	if len(alerts) != 0 {
		t.Errorf("Expected no alerts, got %d", len(alerts))
	}
}

func TestUpdateAlertStatus(t *testing.T) {
	// Setup
	memStore := store.NewMemoryStore()
	alertEngine := services.NewAlertEngine(memStore)
	deviceService := services.NewDeviceService(memStore)

	// Register device and create alert rule
	deviceReq := &models.DeviceRegistrationRequest{
		DeviceID:        "device-alert-003",
		Model:           "IoT-Sensor",
		FirmwareVersion: "1.0.0",
	}
	_, err := deviceService.RegisterDevice(deviceReq)
	if err != nil {
		t.Fatalf("Failed to register device: %v", err)
	}

	ruleReq := &models.AlertRuleRequest{
		Name:      "Test Alert",
		Metric:    "temperature",
		Operator:  ">",
		Threshold: 50.0,
		Severity:  models.SeverityLow,
	}
	_, err = alertEngine.CreateRule(ruleReq)
	if err != nil {
		t.Fatalf("Failed to create alert rule: %v", err)
	}

	// Trigger alert
	telemetry := &models.TelemetryData{
		DeviceID:       "device-alert-003",
		Temperature:    75.0,
		Battery:        50.0,
		SignalStrength: -60,
	}
	err = alertEngine.EvaluateTelemetry(telemetry)
	if err != nil {
		t.Fatalf("Failed to evaluate telemetry: %v", err)
	}

	// Get the generated alert
	alerts, err := alertEngine.GetAlerts("device-alert-003", "")
	if err != nil {
		t.Fatalf("Failed to get alerts: %v", err)
	}

	if len(alerts) == 0 {
		t.Fatal("Expected alert to be generated")
	}

	alertID := alerts[0].ID

	// Update alert status to acknowledged
	err = alertEngine.UpdateAlertStatus(alertID, models.AlertAcknowledged)
	if err != nil {
		t.Fatalf("Failed to update alert status: %v", err)
	}

	// Verify status was updated
	updatedAlert, err := alertEngine.GetAlert(alertID)
	if err != nil {
		t.Fatalf("Failed to get alert: %v", err)
	}

	if updatedAlert.Status != models.AlertAcknowledged {
		t.Errorf("Expected status %s, got %s", models.AlertAcknowledged, updatedAlert.Status)
	}
}


package services

import (
	"fleet-management/internal/models"
	"fleet-management/internal/store"
	"fleet-management/internal/utils"
	"fmt"
	"log"
	"time"
)

// AlertEngine handles alert rule evaluation and alert generation
type AlertEngine struct {
	store *store.MemoryStore
}

// NewAlertEngine creates a new alert engine
func NewAlertEngine(store *store.MemoryStore) *AlertEngine {
	return &AlertEngine{store: store}
}

// CreateRule creates a new alert rule
func (e *AlertEngine) CreateRule(req *models.AlertRuleRequest) (*models.AlertRule, error) {
	// Validate metric
	if req.Metric != "temperature" && req.Metric != "battery" && req.Metric != "signal_strength" {
		return nil, fmt.Errorf("invalid metric: must be temperature, battery, or signal_strength")
	}

	// Validate operator
	if req.Operator != ">" && req.Operator != "<" && req.Operator != ">=" && req.Operator != "<=" && req.Operator != "==" {
		return nil, fmt.Errorf("invalid operator: must be >, <, >=, <=, or ==")
	}

	rule := &models.AlertRule{
		ID:        utils.GenerateID(),
		Name:      req.Name,
		Metric:    req.Metric,
		Operator:  req.Operator,
		Threshold: req.Threshold,
		Severity:  req.Severity,
		Enabled:   true,
		CreatedAt: time.Now(),
	}

	if err := e.store.SaveAlertRule(rule); err != nil {
		return nil, fmt.Errorf("failed to save alert rule: %w", err)
	}

	return rule, nil
}

// GetRule retrieves an alert rule by ID
func (e *AlertEngine) GetRule(id string) (*models.AlertRule, error) {
	return e.store.GetAlertRule(id)
}

// GetAllRules retrieves all alert rules
func (e *AlertEngine) GetAllRules() ([]*models.AlertRule, error) {
	return e.store.GetAllAlertRules()
}

// DeleteRule deletes an alert rule
func (e *AlertEngine) DeleteRule(id string) error {
	return e.store.DeleteAlertRule(id)
}

// EvaluateTelemetry evaluates telemetry data against all alert rules
func (e *AlertEngine) EvaluateTelemetry(telemetry *models.TelemetryData) error {
	rules, err := e.store.GetAllAlertRules()
	if err != nil {
		return err
	}

	for _, rule := range rules {
		if !rule.Enabled {
			continue
		}

		var value float64
		switch rule.Metric {
		case "temperature":
			value = telemetry.Temperature
		case "battery":
			value = telemetry.Battery
		case "signal_strength":
			value = float64(telemetry.SignalStrength)
		default:
			continue
		}

		if e.evaluateCondition(value, rule.Operator, rule.Threshold) {
			alert := &models.Alert{
				ID:        utils.GenerateID(),
				DeviceID:  telemetry.DeviceID,
				RuleID:    rule.ID,
				RuleName:  rule.Name,
				Severity:  rule.Severity,
				Status:    models.AlertActive,
				Message:   fmt.Sprintf("%s %s %.2f (threshold: %.2f)", rule.Metric, rule.Operator, value, rule.Threshold),
				Value:     value,
				Threshold: rule.Threshold,
				CreatedAt: time.Now(),
				UpdatedAt: time.Now(),
			}

			if err := e.store.SaveAlert(alert); err != nil {
				log.Printf("Failed to save alert: %v", err)
			} else {
				log.Printf("🚨 Alert generated: %s for device %s", alert.Message, alert.DeviceID)
			}
		}
	}

	return nil
}

// evaluateCondition evaluates a condition
func (e *AlertEngine) evaluateCondition(value float64, operator string, threshold float64) bool {
	switch operator {
	case ">":
		return value > threshold
	case "<":
		return value < threshold
	case ">=":
		return value >= threshold
	case "<=":
		return value <= threshold
	case "==":
		return value == threshold
	default:
		return false
	}
}

// GetAlerts retrieves alerts with optional filters
func (e *AlertEngine) GetAlerts(deviceID string, status models.AlertStatus) ([]*models.Alert, error) {
	return e.store.GetAlerts(deviceID, status)
}

// GetAlert retrieves a single alert
func (e *AlertEngine) GetAlert(id string) (*models.Alert, error) {
	return e.store.GetAlert(id)
}

// UpdateAlertStatus updates the status of an alert
func (e *AlertEngine) UpdateAlertStatus(id string, status models.AlertStatus) error {
	return e.store.UpdateAlertStatus(id, status)
}

// StartProcessor starts a background processor that periodically checks device statuses
func (e *AlertEngine) StartProcessor(interval time.Duration) {
	ticker := time.NewTicker(interval)
	log.Printf("⚙️  Alert Engine processor started (interval: %v)", interval)

	for range ticker.C {
		// TODO: Add periodic health checks or other background tasks
		// For now, this just demonstrates the background processor pattern
	}
}


package models

import "time"

// CommandStatus represents the status of a command
type CommandStatus string

const (
	CommandPending   CommandStatus = "pending"
	CommandSent      CommandStatus = "sent"
	CommandDelivered CommandStatus = "delivered"
	CommandFailed    CommandStatus = "failed"
)

// Command represents a command to be sent to a device
type Command struct {
	ID        string            `json:"id"`
	DeviceID  string            `json:"device_id"`
	Type      string            `json:"type"`
	Payload   map[string]interface{} `json:"payload"`
	Status    CommandStatus     `json:"status"`
	CreatedAt time.Time         `json:"created_at"`
	SentAt    *time.Time        `json:"sent_at,omitempty"`
}

// CommandRequest represents a request to send a command to a device
type CommandRequest struct {
	Type    string                 `json:"type" binding:"required"`
	Payload map[string]interface{} `json:"payload"`
}


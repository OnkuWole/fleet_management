package utils

import "github.com/google/uuid"

// GenerateID generates a unique identifier
func GenerateID() string {
	return uuid.New().String()
}


package utils

import "time"

// IsDeviceOnline checks if a device is considered online based on last seen time
func IsDeviceOnline(lastSeen time.Time, threshold time.Duration) bool {
	return time.Since(lastSeen) < threshold
}

// GetOnlineThreshold returns the threshold for considering a device online
func GetOnlineThreshold() time.Duration {
	return 5 * time.Minute
}


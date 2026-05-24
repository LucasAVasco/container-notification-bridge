package bridge

import "os"

// GetSocketPath returns the filesystem path of the Unix domain socket used for the bridge.
// It prioritizes the CONTAINER_NOTIFICATION_BRIDGE_SOCKET environment variable.
func GetSocketPath() string {
	socketPath := os.Getenv("CONTAINER_NOTIFICATION_BRIDGE_SOCKET")
	if socketPath != "" {
		return socketPath
	}

	return "/container-notification-bridge/socket"
}

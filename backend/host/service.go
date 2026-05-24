// Package host implements the host-side service of the notification bridge.
// It listens for incoming connections from containers via a Unix domain socket,
// forwards notification requests to the host's D-Bus Session Bus, and relays
// responses and signals back to the connected containers.
package host

import (
	"fmt"
	"log"
	"os"
	"path/filepath"

	"github.com/LucasAVasco/container-notification-bridge/bridge"
	"github.com/LucasAVasco/container-notification-bridge/freedesktop"
	"github.com/LucasAVasco/container-notification-bridge/variant"
	"github.com/LucasAVasco/container-notification-bridge/writer"
	"github.com/godbus/dbus/v5"
)

// RunService initializes and starts the host-side notification bridge service.
// It sets up the Unix domain socket listener, connects to the system D-Bus Session Bus,
// and enters a loop to accept and handle incoming container connections.
func RunService() error {
	socketPath := bridge.GetSocketPath()

	// Cleanup if exists
	if _, err := os.Stat(socketPath); err == nil {
		err := os.Remove(socketPath)
		if err != nil {
			return fmt.Errorf("can not remove socket file: %w", err)
		}
	}

	// Ensure top directory exists
	topDir := filepath.Dir(socketPath)
	err := os.MkdirAll(topDir, 0700)
	if err != nil {
		return fmt.Errorf("can not create top directory: %w", err)
	}

	// Open the listener
	listener, err := bridge.NewListener(socketPath)
	if err != nil {
		return fmt.Errorf("failed to open notification bridge listener: %w", err)
	}

	// Connect to the D-Bus Session Bus
	dbusConn, err := dbus.ConnectSessionBus()
	if err != nil {
		return fmt.Errorf("failed to connect to D-Bus: %w", err)
	}
	defer dbusConn.Close()

	// Configure D-Bus to receive notifications
	err = dbusConn.AddMatchSignal(
		dbus.WithMatchInterface(freedesktop.DbusInterface),
		dbus.WithMatchObjectPath(freedesktop.DbusObjectPath),
	)
	if err != nil {
		return fmt.Errorf("Error adding match rule: %w", err)
	}

	for {
		bridgeConn, err := listener.Accept()
		if err != nil {
			return fmt.Errorf("failed to accept connection: %w", err)
		}
		log.Println("Accepted new connection")

		go func() {
			defer bridgeConn.Close()

			err := handleConnection(dbusConn, bridgeConn)
			if err != nil {
				log.Printf("failed to handle connection: %v\n", err)
			}

			err = bridgeConn.Close()
			if err != nil {
				log.Printf("failed to close connection: %v\n", err)
			}
		}()
	}
}

// handleConnection establishes a connection handler for a newly accepted container connection,
// linking the D-Bus connection and the bridge socket.
func handleConnection(dbusConn *dbus.Conn, bridgeConn *bridge.Conn) error {
	handler := newConnHandler(&ConnHandlerConfig{
		DbusConn:   dbusConn,
		BridgeConn: variant.NewReadWriter(bridgeConn, writer.NewWithMutex(bridgeConn)),
	})
	defer handler.Close()

	err := handler.Handle()
	if err != nil {
		return fmt.Errorf("failed to handle connection: %w", err)
	}

	err = handler.Close()
	if err != nil {
		return fmt.Errorf("failed to close handler: %w", err)
	}

	return nil
}

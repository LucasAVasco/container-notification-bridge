// Package container implements the container-side service of the notification bridge.
// It exports a D-Bus notification interface within the container, capturing notification
// requests and forwarding them to the host via a Unix domain socket bridge.
package container

import (
	"fmt"
	"log"
	"time"

	"github.com/LucasAVasco/container-notification-bridge/bridge"
	"github.com/LucasAVasco/container-notification-bridge/freedesktop"
	"github.com/LucasAVasco/container-notification-bridge/protocol"
	"github.com/LucasAVasco/container-notification-bridge/variant"
	"github.com/LucasAVasco/container-notification-bridge/writer"
	"github.com/godbus/dbus/v5"
	"github.com/vmihailenco/msgpack/v5"
)

// RunService starts the container-side notification bridge service.
// It repeatedly attempts to establish a connection to the host's bridge socket
// and manages the D-Bus interface export within the container.
func RunService() error {
	for {
		err := runBridgeConnection()
		if err != nil {
			log.Printf("failed to run bridge connection: %v", err)
			time.Sleep(1 * time.Second)
		}
	}
}

// runBridgeConnection handles the lifecycle of a single connection to the notification bridge.
// It connects to the host socket, exports the D-Bus notification interface, and processes
// incoming D-Bus calls and signals by forwarding them through the bridge.
func runBridgeConnection() error {
	// Connect to the notification bridge
	bridgeConn, err := bridge.Dial(bridge.GetSocketPath())
	if err != nil {
		return fmt.Errorf("failed to dial to notification bridge: %w", err)
	}
	defer bridgeConn.Close()

	messageConn := variant.NewReadWriter(bridgeConn, writer.NewWithMutex(bridgeConn))

	// Connect to the D-Bus Session Bus
	dbusConn, err := dbus.ConnectSessionBus()
	if err != nil {
		return fmt.Errorf("failed to connect to D-Bus: %w", err)
	}
	defer dbusConn.Close()

	// Receiver handlers
	responseChannel := make(chan *protocol.DbusCallResponse)
	handlers := createReceiverHandlers(messageConn)

	// Export the notification interface
	receiver := NewReceiver(responseChannel, &handlers)
	dbusConn.Export(receiver, freedesktop.DbusObjectPath, freedesktop.DbusInterface)

	// Request to be the primary owner of the notification service name
	reply, err := dbusConn.RequestName(freedesktop.DbusServiceName, dbus.NameFlagReplaceExisting)
	if err != nil || reply != dbus.RequestNameReplyPrimaryOwner {
		return fmt.Errorf("failed to request ownership: %w", err)
	}

	log.Println("Bridge notification server is running...")
	buffer := make([]byte, 0)
	for {
		message, err := messageConn.ReadMessage(&buffer)
		if err != nil {
			return fmt.Errorf("failed to read response: %w", err)
		}

		switch message.Type {
		case protocol.DbusCallResponseMessageType:
			response := protocol.DbusCallResponse{}
			err = msgpack.Unmarshal(message.Content, &response)
			if err != nil {
				return fmt.Errorf("failed to unmarshal response: %w", err)
			}

			responseChannel <- &response

		case protocol.SignalMessageType:
			signal := protocol.Signal{}
			err = msgpack.Unmarshal(message.Content, &signal)
			if err != nil {
				return fmt.Errorf("failed to unmarshal signal: %w", err)
			}

			err = dbusConn.Emit(freedesktop.DbusObjectPath, signal.Name, signal.Body...)
			if err != nil {
				return fmt.Errorf("failed to emit signal: %w", err)
			}
		}
	}
}

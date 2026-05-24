package host

import (
	"fmt"
	"log"

	"github.com/LucasAVasco/container-notification-bridge/freedesktop"
	"github.com/LucasAVasco/container-notification-bridge/protocol"
	"github.com/LucasAVasco/container-notification-bridge/variant"
	"github.com/godbus/dbus/v5"
	"github.com/vmihailenco/msgpack/v5"
)

// ConnHandlerConfig defines the configuration for a connection handler,
// including the D-Bus connection and the bridge socket for communication.
type ConnHandlerConfig struct {
	DbusConn   *dbus.Conn
	BridgeConn *variant.ReadWriter
	OnError    func(err error)
}

// ConnHandler manages a single session between a connected container and the host.
// It tracks active notification IDs to relay relevant signals back to the container.
type ConnHandler struct {
	config           *ConnHandlerConfig
	dbusObject       dbus.BusObject
	notificationsIds map[uint32]bool
}

// newConnHandler initializes a new ConnHandler with the provided configuration.
func newConnHandler(config *ConnHandlerConfig) *ConnHandler {
	if config.OnError == nil {
		config.OnError = func(err error) {
			log.Println(err)
		}
	}
	return &ConnHandler{
		config:           config,
		dbusObject:       config.DbusConn.Object(freedesktop.DbusServiceName, freedesktop.DbusObjectPath),
		notificationsIds: make(map[uint32]bool),
	}
}

// Close releases resources associated with the connection handler.
func (h *ConnHandler) Close() error {
	return nil
}

// Handle processes incoming messages from the container and manages the asynchronous
// relay of host signals to the container.
func (h *ConnHandler) Handle() error {
	go func() {
		err := h.listenHostSignal(func(signal *protocol.Signal) error {
			return h.config.BridgeConn.WriteMessage(protocol.SignalMessageType, signal)
		})
		if err != nil {
			h.config.OnError(err)
		}
	}()

	buffer := make([]byte, 0)
	for {
		variantMessage, err := h.config.BridgeConn.ReadMessage(&buffer)
		if err != nil {
			return fmt.Errorf("failed to read message: %w", err)
		}

		switch variantMessage.Type {
		case protocol.DbusCallMessageType:
			var message protocol.DbusCall
			err := msgpack.Unmarshal(variantMessage.Content, &message)
			if err != nil {
				return fmt.Errorf("failed to unmarshal message: %w", err)
			}

			err = h.handleDbusCall(&message)
			if err != nil {
				return fmt.Errorf("failed to handle dbus call: %w", err)
			}
		}
	}
}

// listenHostSignal monitors the host D-Bus for signals and forwards them to the container
// if the signal's notification ID is being tracked by this handler.
func (h *ConnHandler) listenHostSignal(handler func(signal *protocol.Signal) error) error {
	c := make(chan *dbus.Signal, 10)
	h.config.DbusConn.Signal(c)

	for signal := range c {
		// Check if the signal is tracked by the connection
		id := signal.Body[0].(uint32)
		if _, ok := h.notificationsIds[id]; !ok {
			continue
		}

		// Handle the signal
		signalMessage := protocol.Signal{
			Name: signal.Name,
			Body: signal.Body,
		}

		err := handler(&signalMessage)
		if err != nil {
			return fmt.Errorf("failed to handle signal: %w", err)
		}
	}

	return nil
}

// handleDbusCall processes a D-Bus call request from the container, executes it on the host's
// D-Bus session, and sends the resulting response back to the container.
func (h *ConnHandler) handleDbusCall(message *protocol.DbusCall) error {
	if message.Interface == freedesktop.DbusNotifyCall {
		// Format actions
		actionsRaw := message.Args[5].([]any)
		actions := make([]string, len(actionsRaw))
		for i, v := range actionsRaw {
			actions[i] = v.(string)
		}
		message.Args[5] = actions

		// Format hints
		formattedHints := make(map[string]dbus.Variant)
		for key, value := range message.Args[6].(map[string]any) {
			formattedHints[key] = dbus.MakeVariant(value)
		}
		message.Args[6] = formattedHints
	}

	// Call the method
	call := h.dbusObject.Call(message.Interface, dbus.Flags(message.Flags), message.Args...)

	// Create a response to send to the container
	response := protocol.DbusCallResponse{}
	if call.Err != nil {
		err := fmt.Errorf("failed to call D-Bus: %w", call.Err)
		response.Error = err.Error()
	} else {
		response.Body = call.Body
	}

	// Add or remove notification ID to/from map
	if call.Err == nil {
		switch message.Interface {
		case freedesktop.DbusNotifyCall:
			h.notificationsIds[response.Body[0].(uint32)] = true
		case freedesktop.DbusCloseNotificationCall:
			delete(h.notificationsIds, message.Args[0].(uint32))
		}
	}

	// Send the response
	err := h.config.BridgeConn.WriteMessage(protocol.DbusCallResponseMessageType, &response)
	if err != nil {
		return fmt.Errorf("failed to write response: %w", err)
	}

	return nil
}

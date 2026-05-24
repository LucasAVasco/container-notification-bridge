package container

import (
	"fmt"
	"log"

	"github.com/LucasAVasco/container-notification-bridge/freedesktop"
	"github.com/LucasAVasco/container-notification-bridge/protocol"
	"github.com/LucasAVasco/container-notification-bridge/variant"
	"github.com/godbus/dbus/v5"
)

// SpecVersion is the version of the org.freedesktop.Notifications interface specification.
const SpecVersion = "1.3"

// ReceiverHandlers defines the callback functions triggered by the Receiver
// to facilitate communication with the host bridge.
type ReceiverHandlers struct {
	// The receiver will call this function to send a notification.
	SendMessage func(messageType variant.MessageType, message any) error

	// The receiver will call this function when an error occurs.
	OnError func(err error)
}

// Receiver implements the org.freedesktop.Notifications D-Bus interface within the container.
// It intercepts notification calls and redirects them to the host via the bridge connection.
type Receiver struct {
	responseChannel chan *protocol.DbusCallResponse
	handlers        *ReceiverHandlers
}

// NewReceiver creates a new Receiver instance with the specified response channel and handlers.
func NewReceiver(
	responseChannel chan *protocol.DbusCallResponse,
	handlers *ReceiverHandlers,
) *Receiver {
	if handlers.OnError == nil {
		handlers.OnError = func(err error) {
			log.Println(err)
		}
	}

	return &Receiver{
		responseChannel: responseChannel,
		handlers:        handlers,
	}
}

// Notify implements the D-Bus Notify method. It forwards the notification request to the host
// and waits for a response containing the notification ID.
func (r *Receiver) Notify(
	appName string,
	replacesID uint32,
	appIcon string,
	summary string,
	body string,
	actions []string,
	hints map[string]dbus.Variant,
	expireTimeout int32,
) (id uint32, dbusError *dbus.Error) {
	id, err := r.notify(appName, replacesID, appIcon, summary, body, actions, hints, expireTimeout)
	if err != nil {
		r.handlers.OnError(err)
		return 0, &dbus.Error{
			Name: "notification-bridge.Notify",
			Body: []any{err.Error()},
		}
	}

	return id, nil
}

func (r *Receiver) notify(
	appName string,
	replacesID uint32,
	appIcon string,
	summary string,
	body string,
	actions []string,
	hints map[string]dbus.Variant,
	expireTimeout int32,
) (id uint32, err error) {
	// Convert the hints to a structure that can be marshaled
	formattedHints := make(map[string]any)
	for key, value := range hints {
		formattedHints[key] = value.Value()
	}

	// Marshal the message
	message := protocol.DbusCall{
		Interface: freedesktop.DbusNotifyCall,
		Args:      []any{appName, replacesID, appIcon, summary, body, actions, formattedHints, expireTimeout},
	}

	// Send the message
	err = r.handlers.SendMessage(protocol.DbusCallMessageType, &message)
	if err != nil {
		return 0, fmt.Errorf("failed to write message: %w", err)
	}

	// Get the response from the host
	response := <-r.responseChannel
	if response.Error != "" {
		return 0, fmt.Errorf("response has error: %s", response.Error)
	}

	return response.Body[0].(uint32), nil
}

// CloseNotification implements the D-Bus CloseNotification method. It requests the host
// to close the notification with the given ID.
func (r *Receiver) CloseNotification(id uint32) *dbus.Error {
	err := r.closeNotification(id)
	if err != nil {
		r.handlers.OnError(err)
		return &dbus.Error{
			Name: "notification-bridge.CloseNotification",
			Body: []any{err.Error()},
		}
	}

	return nil
}

func (r *Receiver) closeNotification(id uint32) error {
	// Send the message
	message := protocol.DbusCall{
		Interface: freedesktop.DbusCloseNotificationCall,
		Args:      []any{id},
	}

	err := r.handlers.SendMessage(protocol.DbusCallMessageType, &message)
	if err != nil {
		return fmt.Errorf("failed to close notification: %w", err)
	}

	// Get the response from the host
	response := <-r.responseChannel
	if response.Error != "" {
		return fmt.Errorf("response has error: %s", response.Error)
	}

	return nil
}

// GetServerInformation implements the D-Bus GetServerInformation method, returning
// details about the bridge server from the host.
func (r *Receiver) GetServerInformation() (string, string, string, string, *dbus.Error) {
	name, vendor, version, specVersion, err := r.getServerInformation()
	if err != nil {
		r.handlers.OnError(err)

		return "", "", "", "", &dbus.Error{
			Name: "notification-bridge.GetServerInformation",
			Body: []any{err.Error()},
		}
	}

	return name, vendor, version, specVersion, nil
}

func (r *Receiver) getServerInformation() (string, string, string, string, error) {
	// Send the message
	message := protocol.DbusCall{
		Interface: freedesktop.DbusGetServerInformationCall,
		Args:      []any{},
	}

	err := r.handlers.SendMessage(protocol.DbusCallMessageType, &message)
	if err != nil {
		return "", "", "", "", fmt.Errorf("failed to get server information: %w", err)
	}

	// Get the response from the host
	response := <-r.responseChannel
	if response.Error != "" {
		return "", "", "", "", fmt.Errorf("response has error: %s", response.Error)
	}

	return response.Body[0].(string), response.Body[1].(string), response.Body[2].(string), response.Body[3].(string), nil
}

// GetCapabilities implements the D-Bus GetCapabilities method, returning the
// features supported by the host notification server.
func (r *Receiver) GetCapabilities() ([]string, *dbus.Error) {
	capabilities, err := r.getCapabilities()
	if err != nil {
		r.handlers.OnError(err)

		return []string{}, &dbus.Error{
			Name: "notification-bridge.GetCapabilities",
			Body: []any{err.Error()},
		}
	}

	return capabilities, nil
}

func (r *Receiver) getCapabilities() ([]string, error) {
	// Send the message
	message := protocol.DbusCall{
		Interface: freedesktop.DbusGetCapabilitiesCall,
		Args:      []any{},
	}

	err := r.handlers.SendMessage(protocol.DbusCallMessageType, &message)
	if err != nil {
		return nil, fmt.Errorf("failed to get capabilities: %w", err)
	}

	// Get the response from the host
	response := <-r.responseChannel
	if response.Error != "" {
		return nil, fmt.Errorf("response has error: %s", response.Error)
	}

	capabilities := response.Body[0].([]any)
	stringCapabilities := make([]string, 0, len(capabilities))
	for _, capability := range capabilities {
		stringCapabilities = append(stringCapabilities, capability.(string))
	}

	return stringCapabilities, nil
}

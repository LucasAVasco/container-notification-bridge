package container

import (
	"fmt"
	"log"

	"github.com/LucasAVasco/container-notification-bridge/variant"
)

// createReceiverHandlers initializes the handler functions used by the D-Bus notification receiver
// to send messages over the bridge and handle errors.
func createReceiverHandlers(
	writer *variant.ReadWriter,
) ReceiverHandlers {
	handlers := ReceiverHandlers{}

	handlers.SendMessage = func(messageType variant.MessageType, message any) error {
		err := writer.WriteMessage(messageType, message)
		if err != nil {
			return fmt.Errorf("failed to write message: %w", err)
		}

		return nil
	}

	handlers.OnError = func(err error) {
		log.Println(err)
	}

	return handlers
}

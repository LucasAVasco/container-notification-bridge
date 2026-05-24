// Package variant provides a generic message encapsulation (variant message) that allows
// different types of data to be transmitted over the bridge by tagging them with a MessageType.
package variant

// MessageType identifies the schema or purpose of the encapsulated message content.
type MessageType uint

// Message is a generic container for data being sent over the bridge.
// It consists of a type tag and the binary payload.
type Message struct {
	Type    MessageType // The type of the message, used to determine how to decode the content
	Content []byte      // The content of the message. Can be decoded to get the actual message
}

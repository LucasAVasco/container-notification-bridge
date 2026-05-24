package protocol

import "github.com/LucasAVasco/container-notification-bridge/variant"

// Message types used to identify the nature of the data being transferred over the bridge.
const (
	DbusCallMessageType variant.MessageType = iota
	DbusCallResponseMessageType
	SignalMessageType
)

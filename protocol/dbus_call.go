package protocol

// DbusCall represents a D-Bus method call forwarded from the container to the host.
type DbusCall struct {
	Interface string
	Flags     byte
	Args      []any
}

// DbusCallResponse represents the response to a D-Bus method call, relayed from the host back to the container.
type DbusCallResponse struct {
	Error string
	Body  []any
}

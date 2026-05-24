package protocol

// Signal represents a D-Bus signal relayed from the host to the container.
type Signal struct {
	Name string
	Body []any
}

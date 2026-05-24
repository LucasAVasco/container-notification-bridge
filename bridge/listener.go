// Package bridge provides the communication primitives used to relay messages
// between the container and the host notification services.
package bridge

import (
	"fmt"
	"net"
)

// Listener is a listener that can be used to accept connections between the container and the host
type Listener struct {
	listener net.Listener
	closed   bool
}

// NewListener creates a new listener to listen for connections at the given socket path. It replaces the socket file if it already exists
// or creates a new one if it doesn't
func NewListener(socketPath string) (*Listener, error) {
	listener, err := net.Listen("unix", socketPath)
	if err != nil {
		return nil, fmt.Errorf("can not listen: %w", err)
	}

	return &Listener{listener: listener}, nil
}

// Accept accepts a new connection
func (l *Listener) Accept() (*Conn, error) {
	conn, err := l.listener.Accept()
	if err != nil {
		return nil, fmt.Errorf("can not accept connection: %w", err)
	}
	return &Conn{conn: conn}, nil
}

// Close closes the listener. Can be called multiple times
func (l *Listener) Close() error {
	if l.closed {
		return nil
	}
	err := l.listener.Close()
	l.closed = true
	return err
}

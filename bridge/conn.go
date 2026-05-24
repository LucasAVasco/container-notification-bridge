package bridge

import (
	"encoding/binary"
	"fmt"
	"io"
	"net"
)

// Conn represents a network connection between a container and the host notification bridge.
// It provides methods for reading and writing framed messages over a Unix domain socket.
type Conn struct {
	conn   net.Conn
	closed bool
}

// Dial establishes a connection to the notification bridge socket at the specified path.
func Dial(socketPath string) (*Conn, error) {
	conn, err := net.Dial("unix", socketPath)
	if err != nil {
		return nil, fmt.Errorf("can not dial to socket file: %w", err)
	}

	return &Conn{conn: conn}, nil
}

// Write sends a message over the connection.
//
// To ensure the entire message is received correctly over the stream, Write prefixes the
// message with its size as a 4-byte little-endian integer.
// It returns the number of bytes written and any error encountered.
func (c *Conn) Write(message []byte) (int, error) {
	// Message size (uint32)
	val := len(message)
	buf := make([]byte, 4)
	binary.LittleEndian.PutUint32(buf, uint32(val))
	size, err := c.conn.Write(buf)
	if err != nil {
		return 0, fmt.Errorf("can not write message size: %w", err)
	}
	if size != 4 {
		return 0, fmt.Errorf("can not write all message size: %w", err)
	}

	// Message
	size, err = c.conn.Write(message)
	if err != nil {
		return 0, fmt.Errorf("can not write message: %w", err)
	}

	if size != len(message) {
		return 0, fmt.Errorf("can not write all message: %w", err)
	}

	return len(message), nil
}

// Read receives a message from the connection.
//
// It first reads the 4-byte size prefix to determine the message length, then reads
// the corresponding number of bytes into the provided buffer.
func (c *Conn) Read(buffer *[]byte) error {
	// Message size (uint32)
	sizeBuffer := make([]byte, 4)
	n, err := io.ReadFull(c.conn, sizeBuffer)
	if err != nil {
		return fmt.Errorf("can not read message size: %w", err)
	}
	if n != 4 {
		return fmt.Errorf("can not read all message size: %w", err)
	}

	size := binary.LittleEndian.Uint32(sizeBuffer)

	// Expand the buffer if needed
	if len(*buffer) < int(size) {
		*buffer = make([]byte, size)
	}

	// Message
	n, err = io.ReadFull(c.conn, (*buffer)[:size])
	if err != nil {
		return fmt.Errorf("can not read message: %w", err)
	}
	if n != int(size) {
		return fmt.Errorf("can not read all message: %w", err)
	}
	return err
}

// Close terminates the connection. It is safe to call Close multiple times.
func (c *Conn) Close() error {
	if c.closed {
		return nil
	}
	err := c.conn.Close()
	c.closed = true
	return err
}

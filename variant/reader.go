package variant

import (
	"fmt"

	"github.com/vmihailenco/msgpack/v5"
)

// GrowReader defines an interface for reading data into a buffer that can
// be automatically resized to accommodate the message length.
type GrowReader interface {
	Read(buffer *[]byte) error
}

// Reader implements a message decoder that reads binary data from a GrowReader
// and decodes it into a variant.Message.
type Reader struct {
	reader GrowReader
}

// NewReader creates a new Reader for the given GrowReader.
func NewReader(reader GrowReader) *Reader {
	return &Reader{
		reader: reader,
	}
}

// ReadMessage reads the next encoded variant message from the reader,
// decoding it into a variant.Message structure.
func (r *Reader) ReadMessage(buffer *[]byte) (*Message, error) {
	err := r.reader.Read(buffer)
	if err != nil {
		return nil, fmt.Errorf("failed to read message: %w", err)
	}

	var message Message
	err = msgpack.Unmarshal(*buffer, &message)
	if err != nil {
		return nil, fmt.Errorf("failed to unmarshal message: %w", err)
	}

	return &message, nil
}

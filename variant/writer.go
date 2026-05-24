package variant

import (
	"fmt"
	"io"

	"github.com/vmihailenco/msgpack/v5"
)

// Writer implements a message encoder that wraps data into a variant.Message
// and writes it to the underlying io.Writer.
type Writer struct {
	writer io.Writer
}

// NewWriter creates a new Writer for the given io.Writer.
func NewWriter(writer io.Writer) *Writer {
	return &Writer{
		writer: writer,
	}
}

// WriteMessage encodes the provided message using msgpack, wraps it in a variant.Message
// with the specified type, and writes the final encoded variant message to the underlying writer.
func (w *Writer) WriteMessage(messageType MessageType, message any) error {
	encoded, err := msgpack.Marshal(message)
	if err != nil {
		return fmt.Errorf("failed to marshal message: %w", err)
	}

	variantMessage := Message{
		Type:    messageType,
		Content: encoded,
	}

	encodedVariantMessage, err := msgpack.Marshal(&variantMessage)
	if err != nil {
		return fmt.Errorf("failed to marshal message: %w", err)
	}

	_, err = w.writer.Write(encodedVariantMessage)
	if err != nil {
		return fmt.Errorf("failed to write message: %w", err)
	}

	return nil
}

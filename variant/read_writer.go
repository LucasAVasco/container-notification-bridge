package variant

import "io"

// ReadWriter combines Reader and Writer to provide bidirectional variant message communication.
type ReadWriter struct {
	*Reader
	*Writer
}

// NewReadWriter creates a new ReadWriter that encapsulates a GrowReader and an io.Writer.
func NewReadWriter(reader GrowReader, writer io.Writer) *ReadWriter {
	return &ReadWriter{
		Reader: NewReader(reader),
		Writer: NewWriter(writer),
	}
}

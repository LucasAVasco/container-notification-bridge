// Package writer provides utility wrappers for io.Writer to add capabilities such as thread safety.
package writer

import (
	"io"
	"sync"
)

// WithMutex is a thread-safe wrapper around an io.Writer.
// It uses a mutex to synchronize concurrent Write calls.
type WithMutex struct {
	writer io.Writer
	mutex  sync.Mutex
}

// NewWithMutex creates a new WithMutex wrapper for the provided io.Writer.
func NewWithMutex(writer io.Writer) *WithMutex {
	return &WithMutex{
		writer: writer,
	}
}

// Write implements the io.Writer interface, ensuring that only one goroutine can write to the underlying writer at a time.
func (w *WithMutex) Write(p []byte) (n int, err error) {
	w.mutex.Lock()
	defer w.mutex.Unlock()

	return w.writer.Write(p)
}

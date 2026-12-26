// Package hijack holds the two-way connection of attach and exec sessions.
package hijack

import (
	"errors"
	"io"
)

// Conn is an upgraded connection to a process. Reads return its output and
// writes go to its standard input. Without a TTY the output is multiplexed
// and can be split with pkg/stdcopy.
type Conn struct {
	io.ReadWriteCloser
	stop func() bool
}

// New wraps rwc. stop, if not nil, is called by Close.
func New(rwc io.ReadWriteCloser, stop func() bool) *Conn {
	return &Conn{ReadWriteCloser: rwc, stop: stop}
}

// CloseWrite signals the end of standard input and keeps output readable.
func (c *Conn) CloseWrite() error {
	if w, ok := c.ReadWriteCloser.(interface{ CloseWrite() error }); ok {
		return w.CloseWrite()
	}
	return errors.New("connection does not support half-close")
}

// Close closes the connection.
func (c *Conn) Close() error {
	if c.stop != nil {
		c.stop()
	}
	return c.ReadWriteCloser.Close()
}

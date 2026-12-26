package container

// ResizeOptions is the new terminal size of a container.
type ResizeOptions struct {
	Height uint16
	Width  uint16
}

// AttachOptions selects the streams of an attach session.
type AttachOptions struct {
	Stdin  bool
	Stdout bool
	Stderr bool

	// Logs also replays the output produced before attaching.
	Logs       bool
	DetachKeys string
}

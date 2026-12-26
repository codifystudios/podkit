package container

// AttachOptions selects the streams of an attach session.
type AttachOptions struct {
	Stdin  bool
	Stdout bool
	Stderr bool

	// Logs also replays the output produced before attaching.
	Logs       bool
	DetachKeys string
}

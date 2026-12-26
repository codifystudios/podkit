// Package exec contains the types of the Libpod exec API.
package exec

// CreateOptions describes a process to run in a running container.
type CreateOptions struct {
	Cmd          []string `json:"Cmd"`
	Env          []string `json:"Env,omitempty"`
	WorkingDir   string   `json:"WorkingDir,omitempty"`
	User         string   `json:"User,omitempty"`
	Privileged   bool     `json:"Privileged,omitempty"`
	Tty          bool     `json:"Tty,omitempty"`
	AttachStdin  bool     `json:"AttachStdin,omitempty"`
	AttachStdout bool     `json:"AttachStdout,omitempty"`
	AttachStderr bool     `json:"AttachStderr,omitempty"`
	DetachKeys   string   `json:"DetachKeys,omitempty"`
	// ConsoleSize is the initial height and width of the terminal.
	ConsoleSize *[2]uint16 `json:"ConsoleSize,omitempty"`
}

// StartOptions configures an attached session.
type StartOptions struct {
	Tty    bool
	Height uint16
	Width  uint16
}

// Session describes an exec session.
type Session struct {
	ID          string
	ContainerID string
	Running     bool
	Pid         int
	ExitCode    int
	OpenStdin   bool
	OpenStdout  bool
	OpenStderr  bool
	CanRemove   bool
	DetachKeys  string
}

// KillOptions configures signalling the process of a session.
type KillOptions struct {
	// Signal is a name or number, such as TERM or 9. It is required.
	Signal string
}

// RemoveOptions configures deleting a session.
type RemoveOptions struct {
	// Force also removes a running session.
	Force bool
}

// ResizeOptions is the new terminal size of a session.
type ResizeOptions struct {
	Height uint16
	Width  uint16
	// IgnoreNotRunning suppresses the error for a session that has ended.
	IgnoreNotRunning bool
}

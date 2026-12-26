package types

import (
	"fmt"
	"strconv"
	"strings"
	"time"

	"go.yaml.in/yaml/v3"
)

// Words is a command. An empty one clears the default of the image, nil keeps it.
type Words []string

// IsZero keeps empty commands apart from absent ones when written as YAML.
func (w Words) IsZero() bool { return w == nil }

// Int, Float and Bool also accept strings, as interpolated values are often
// quoted.
type (
	Int   int64
	Float float64
	Bool  bool
)

// Mode is a file mode, read as octal if it starts with 0.
type Mode uint32

// ByteSize is a number of bytes, written as 1024, "512m" or "1gb".
type ByteSize int64

// Duration is written as "1m30s".
type Duration time.Duration

func (v *Int) UnmarshalYAML(n *yaml.Node) error {
	i, err := strconv.ParseInt(n.Value, 10, 64)
	if err != nil {
		return fmt.Errorf("line %d: %q is not an integer", n.Line, n.Value)
	}
	*v = Int(i)
	return nil
}

func (v *Mode) UnmarshalYAML(n *yaml.Node) error {
	m, err := strconv.ParseUint(n.Value, 0, 32)
	if err != nil || m > 0o7777 {
		return fmt.Errorf("line %d: %q is not a file mode", n.Line, n.Value)
	}
	*v = Mode(m)
	return nil
}

func (v *Float) UnmarshalYAML(n *yaml.Node) error {
	f, err := strconv.ParseFloat(n.Value, 64)
	if err != nil {
		return fmt.Errorf("line %d: %q is not a number", n.Line, n.Value)
	}
	*v = Float(f)
	return nil
}

func (v *Bool) UnmarshalYAML(n *yaml.Node) error {
	switch strings.ToLower(n.Value) {
	case "true", "yes", "on":
		*v = true
	case "false", "no", "off":
		*v = false
	default:
		return fmt.Errorf("line %d: %q is not a boolean", n.Line, n.Value)
	}
	return nil
}

func (v *ByteSize) UnmarshalYAML(n *yaml.Node) error {
	size, err := ParseSize(n.Value)
	if err != nil {
		return fmt.Errorf("line %d: %w", n.Line, err)
	}
	*v = ByteSize(size)
	return nil
}

// ParseSize reads a byte size with an optional binary unit.
func ParseSize(s string) (int64, error) {
	text := strings.ToLower(strings.TrimSpace(s))
	if text == "-1" {
		return -1, nil
	}
	text = strings.TrimSuffix(text, "b")
	// kib and the like mean the same as kb.
	if unit, ok := strings.CutSuffix(text, "i"); ok && strings.IndexByte("kmgt", last(unit)) >= 0 {
		text = unit
	}
	factor := int64(1)
	if i := strings.IndexByte("kmgt", last(text)); i >= 0 {
		factor <<= 10 * (i + 1)
		text = text[:len(text)-1]
	}
	number, err := strconv.ParseFloat(text, 64)
	if err != nil || number < 0 {
		return 0, fmt.Errorf("%q is not a size", s)
	}
	return int64(number * float64(factor)), nil
}

func last(s string) byte {
	if s == "" {
		return 0
	}
	return s[len(s)-1]
}

// MarshalYAML writes the form that UnmarshalYAML reads.
func (v Duration) MarshalYAML() (any, error) {
	return time.Duration(v).String(), nil
}

func (v *Duration) UnmarshalYAML(n *yaml.Node) error {
	d, err := time.ParseDuration(n.Value)
	if err != nil || d < 0 {
		return fmt.Errorf("line %d: %q is not a duration", n.Line, n.Value)
	}
	*v = Duration(d)
	return nil
}

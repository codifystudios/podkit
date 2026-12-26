package loader

import (
	"errors"
	"fmt"
	"strings"

	"go.yaml.in/yaml/v3"
)

// Lookup returns the value of a variable.
type Lookup func(name string) (string, bool)

// Interpolate expands $VAR, ${VAR}, the default and error forms and $$.
func Interpolate(s string, lookup Lookup) (string, error) {
	var out strings.Builder
	for {
		i := strings.IndexByte(s, '$')
		if i < 0 {
			out.WriteString(s)
			return out.String(), nil
		}
		out.WriteString(s[:i])
		s = s[i+1:]

		switch {
		case strings.HasPrefix(s, "$"):
			out.WriteByte('$')
			s = s[1:]
		case strings.HasPrefix(s, "{"):
			end := closing(s)
			if end < 0 {
				return "", errors.New("unterminated ${")
			}
			value, err := expand(s[1:end], lookup)
			if err != nil {
				return "", err
			}
			out.WriteString(value)
			s = s[end+1:]
		default:
			n := nameLength(s)
			if n == 0 {
				out.WriteByte('$')
				continue
			}
			value, _ := lookup(s[:n])
			out.WriteString(value)
			s = s[n:]
		}
	}
}

// closing returns the index of the brace that closes s[0].
func closing(s string) int {
	depth := 0
	for i := range len(s) {
		switch s[i] {
		case '{':
			depth++
		case '}':
			if depth--; depth == 0 {
				return i
			}
		}
	}
	return -1
}

func nameLength(s string) int {
	for i := range len(s) {
		c := s[i]
		if c != '_' && (c < 'a' || c > 'z') && (c < 'A' || c > 'Z') && (i == 0 || c < '0' || c > '9') {
			return i
		}
	}
	return len(s)
}

func expand(expr string, lookup Lookup) (string, error) {
	n := nameLength(expr)
	if n == 0 {
		return "", fmt.Errorf("invalid interpolation ${%s}", expr)
	}
	name, rest := expr[:n], expr[n:]
	value, set := lookup(name)
	if rest == "" {
		return value, nil
	}

	// With a colon an empty value counts as unset.
	if strings.HasPrefix(rest, ":") {
		rest, set = rest[1:], set && value != ""
	}
	if rest == "" {
		return "", fmt.Errorf("invalid interpolation ${%s}", expr)
	}
	op, word := rest[0], rest[1:]
	switch {
	case op == '-' && set, op == '?' && set:
		return value, nil
	case op == '-':
		return Interpolate(word, lookup)
	case op == '+' && set:
		return Interpolate(word, lookup)
	case op == '+':
		return "", nil
	case op == '?':
		message, err := Interpolate(word, lookup)
		if err != nil {
			return "", err
		}
		return "", fmt.Errorf("variable %s is required: %s", name, message)
	}
	return "", fmt.Errorf("invalid interpolation ${%s}", expr)
}

// interpolateNode expands the values of a YAML tree, not its keys. Every value
// but a literal null becomes a string, so that YAML does not turn 0123 or 1.10
// into another number. The model parses numbers itself.
func interpolateNode(n *yaml.Node, lookup Lookup) error {
	if strings.HasPrefix(n.Tag, "!") && !strings.HasPrefix(n.Tag, "!!") {
		return fmt.Errorf("line %d: the tag %s is not supported", n.Line, n.Tag)
	}
	switch n.Kind {
	case yaml.ScalarNode:
		if strings.Contains(n.Value, "$") {
			value, err := Interpolate(n.Value, lookup)
			if err != nil {
				return fmt.Errorf("line %d: %w", n.Line, err)
			}
			n.Value = value
		} else if n.ShortTag() == "!!null" {
			return nil
		}
		n.Tag = "!!str"
	case yaml.MappingNode:
		for i := 1; i < len(n.Content); i += 2 {
			if err := interpolateNode(n.Content[i], lookup); err != nil {
				return err
			}
		}
	case yaml.DocumentNode, yaml.SequenceNode:
		for _, child := range n.Content {
			if err := interpolateNode(child, lookup); err != nil {
				return err
			}
		}
	}
	return nil
}

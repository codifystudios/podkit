package loader

import (
	"errors"
	"strings"
)

// splitWords splits a command line like a POSIX shell, without expansion.
func splitWords(s string) ([]string, error) {
	words := []string{}
	var word strings.Builder
	var quote rune
	started, escaped := false, false

	for _, r := range s {
		switch {
		case escaped:
			word.WriteRune(r)
			escaped = false
		case r == '\\' && quote != '\'':
			escaped, started = true, true
		case quote != 0:
			if r == quote {
				quote = 0
			} else {
				word.WriteRune(r)
			}
		case r == '\'' || r == '"':
			quote, started = r, true
		case r == ' ' || r == '\t' || r == '\n':
			if started {
				words = append(words, word.String())
				word.Reset()
				started = false
			}
		default:
			word.WriteRune(r)
			started = true
		}
	}
	if quote != 0 || escaped {
		return nil, errors.New("unterminated quote or escape")
	}
	if started {
		words = append(words, word.String())
	}
	return words, nil
}

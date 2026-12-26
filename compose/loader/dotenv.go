package loader

import (
	"fmt"
	"os"
	"strings"
)

// readEnv parses a .env or env_file. Unquoted and double quoted values are
// interpolated with earlier entries and lookup. A name without a value is
// taken from lookup.
func readEnv(path string, lookup Lookup) (map[string]string, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}

	env := map[string]string{}
	resolve := func(name string) (string, bool) {
		if v, ok := lookup(name); ok {
			return v, true
		}
		v, ok := env[name]
		return v, ok
	}

	text := strings.ReplaceAll(string(data), "\r\n", "\n")
	for line := 1; text != ""; line++ {
		var entry string
		entry, text, _ = strings.Cut(text, "\n")
		entry = strings.TrimSpace(entry)
		if entry == "" || strings.HasPrefix(entry, "#") {
			continue
		}
		entry = strings.TrimPrefix(entry, "export ")

		name, value, found := strings.Cut(entry, "=")
		name = strings.TrimSpace(name)
		if name == "" || strings.ContainsAny(name, " \t") {
			return nil, fmt.Errorf("%s:%d: invalid line", path, line)
		}
		if !found {
			if v, ok := lookup(name); ok {
				env[name] = v
			}
			continue
		}

		value = strings.TrimSpace(value)
		quote := byte(0)
		if value != "" && (value[0] == '"' || value[0] == '\'') {
			quote = value[0]
			// A quoted value may span lines.
			rest := value[1:]
			for closingQuote(rest, quote) < 0 && text != "" {
				var next string
				next, text, _ = strings.Cut(text, "\n")
				rest += "\n" + next
				line++
			}
			end := closingQuote(rest, quote)
			if end < 0 {
				return nil, fmt.Errorf("%s:%d: unterminated quote", path, line)
			}
			value = rest[:end]
		} else if i := strings.Index(value, " #"); i >= 0 {
			value = strings.TrimSpace(value[:i])
		}

		if quote == '"' {
			value = strings.NewReplacer(`\n`, "\n", `\t`, "\t", `\"`, `"`, `\\`, `\`).Replace(value)
		}
		if quote != '\'' {
			if value, err = Interpolate(value, resolve); err != nil {
				return nil, fmt.Errorf("%s:%d: %w", path, line, err)
			}
		}
		env[name] = value
	}
	return env, nil
}

func closingQuote(s string, quote byte) int {
	for i := 0; i < len(s); i++ {
		switch {
		case s[i] == '\\' && quote == '"':
			i++
		case s[i] == quote:
			return i
		}
	}
	return -1
}

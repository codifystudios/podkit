package loader

import (
	"fmt"
	"slices"
)

// merge lays over on base following the Compose merge rules.
func merge(key string, base, over any) any {
	switch o := over.(type) {
	case nil:
		return base
	case object:
		b, ok := base.(object)
		if !ok {
			return o
		}
		out := object{}
		for k, v := range b {
			out[k] = v
		}
		for k, v := range o {
			out[k] = merge(k, out[k], v)
		}
		return out
	case []any:
		b, ok := base.([]any)
		if !ok || key == "command" || key == "entrypoint" || key == "test" {
			return o
		}
		out := slices.Clone(b)
		for _, item := range o {
			id := identity(key, item)
			i := slices.IndexFunc(out, func(x any) bool { return identity(key, x) == id })
			if i < 0 {
				out = append(out, item)
			} else {
				out[i] = item
			}
		}
		return out
	}
	return over
}

// identity tells which list entries replace each other.
func identity(key string, item any) string {
	m, ok := item.(object)
	if !ok {
		return fmt.Sprint(item)
	}
	switch key {
	case "ports":
		return fmt.Sprint(m["host_ip"], m["published"], m["target"], m["protocol"])
	case "volumes":
		return fmt.Sprint(m["target"])
	case "secrets", "configs":
		if target, ok := m["target"]; ok {
			return fmt.Sprint(target)
		}
		return fmt.Sprint(m["source"])
	case "env_file":
		return fmt.Sprint(m["path"])
	}
	return fmt.Sprint(m)
}

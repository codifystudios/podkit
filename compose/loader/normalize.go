package loader

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strconv"
	"strings"

	"github.com/codifystudios/podkit/compose/types"
)

// The normalizers turn short forms into long ones, so that files can be merged
// and decoded strictly. Relative paths are resolved against dir.

type object = map[string]any

func normalize(doc object, dir string, lookup Lookup) error {
	for _, section := range []string{"networks", "volumes", "secrets", "configs"} {
		entries, err := sectionOf(doc, section)
		if err != nil {
			return err
		}
		for name, value := range entries {
			entry, ok := value.(object)
			if value == nil {
				entry, ok = object{}, true
				entries[name] = entry
			}
			if !ok {
				return fmt.Errorf("%s.%s must be a mapping", section, name)
			}
			if file, ok := entry["file"].(string); ok {
				entry["file"] = resolvePath(dir, file)
			}
			for _, key := range []string{"labels", "driver_opts"} {
				if err := toMapping(entry, key, ""); err != nil {
					return fmt.Errorf("%s.%s: %w", section, name, err)
				}
			}
		}
	}

	services, err := sectionOf(doc, "services")
	if err != nil {
		return err
	}
	for name, value := range services {
		service, ok := value.(object)
		if value == nil {
			service, ok = object{}, true
			services[name] = service
		}
		if !ok {
			return fmt.Errorf("services.%s must be a mapping", name)
		}
		if err := normalizeService(service, dir, lookup); err != nil {
			return fmt.Errorf("services.%s: %w", name, err)
		}
	}
	return nil
}

func sectionOf(doc object, key string) (object, error) {
	value, ok := doc[key]
	if !ok || value == nil {
		delete(doc, key)
		return nil, nil
	}
	section, ok := value.(object)
	if !ok {
		return nil, fmt.Errorf("%s must be a mapping", key)
	}
	return section, nil
}

func normalizeService(s object, dir string, lookup Lookup) error {
	for _, key := range []string{"command", "entrypoint"} {
		if text, ok := s[key].(string); ok {
			words, err := splitWords(text)
			if err != nil {
				return fmt.Errorf("%s: %w", key, err)
			}
			s[key] = toAny(words)
		}
	}

	if err := toMapping(s, "environment", nil); err != nil {
		return err
	}
	for _, key := range []string{"labels", "annotations", "sysctls"} {
		if err := toMapping(s, key, ""); err != nil {
			return err
		}
	}
	for _, key := range []string{"dns", "dns_search", "dns_opt", "tmpfs"} {
		if v, ok := s[key]; ok {
			if _, list := v.([]any); !list {
				s[key] = []any{v}
			}
		}
	}

	if text, ok := s["build"].(string); ok {
		s["build"] = object{"context": text}
	}
	if build, ok := s["build"].(object); ok {
		if err := normalizeBuild(build, dir, lookup); err != nil {
			return fmt.Errorf("build: %w", err)
		}
	}
	if text, ok := s["extends"].(string); ok {
		s["extends"] = object{"service": text}
	}
	if extends, ok := s["extends"].(object); ok {
		if file, ok := extends["file"].(string); ok {
			extends["file"] = resolvePath(dir, file)
		}
	}
	if v, ok := s["env_file"]; ok {
		list, err := envFiles(v, dir)
		if err != nil {
			return err
		}
		s["env_file"] = list
	}

	if list, ok := s["networks"].([]any); ok {
		networks := object{}
		for _, name := range list {
			networks[scalar(name)] = nil
		}
		s["networks"] = networks
	}
	if err := dependencies(s); err != nil {
		return err
	}
	if health, ok := s["healthcheck"].(object); ok {
		if text, ok := health["test"].(string); ok {
			health["test"] = []any{"CMD-SHELL", text}
		}
	}

	references(s, "secrets")
	references(s, "configs")
	gpus(s)
	if list, ok := s["ulimits"].(object); ok {
		for name, v := range list {
			if _, long := v.(object); !long {
				list[name] = object{"soft": v, "hard": v}
			}
		}
	}
	if err := extraHosts(s); err != nil {
		return err
	}
	if err := ports(s); err != nil {
		return err
	}
	return mounts(s, dir)
}

func normalizeBuild(b object, dir string, lookup Lookup) error {
	context, _ := b["context"].(string)
	if context == "" {
		context = "."
	}
	if !isRemote(context) {
		context = resolvePath(dir, context)
	}
	b["context"] = context

	if err := toMapping(b, "args", nil); err != nil {
		return err
	}
	// Arguments without a value come from the environment.
	if args, ok := b["args"].(object); ok {
		for name, v := range args {
			if v == nil {
				if value, set := lookup(name); set {
					args[name] = value
				} else {
					delete(args, name)
				}
			}
		}
	}
	if err := toMapping(b, "labels", ""); err != nil {
		return err
	}
	if err := toMapping(b, "additional_contexts", ""); err != nil {
		return err
	}
	if contexts, ok := b["additional_contexts"].(object); ok {
		for name, v := range contexts {
			if value := scalar(v); !isRemote(value) {
				contexts[name] = resolvePath(dir, value)
			}
		}
	}
	references(b, "secrets")
	return extraHosts(b)
}

// references expands the short form of secret and config lists.
func references(m object, key string) {
	list, ok := m[key].([]any)
	if !ok {
		return
	}
	for i, v := range list {
		if _, long := v.(object); !long {
			list[i] = object{"source": v}
		}
	}
}

// gpus expands the word all.
func gpus(s object) {
	if s["gpus"] == "all" {
		s["gpus"] = []any{object{"count": "all"}}
	}
}

func isRemote(s string) bool {
	return strings.Contains(s, "://") || strings.HasPrefix(s, "git@")
}

func resolvePath(dir, path string) string {
	if path == "~" || strings.HasPrefix(path, "~/") {
		if home, err := os.UserHomeDir(); err == nil {
			path = home + path[1:]
		}
	}
	if !filepath.IsAbs(path) {
		path = filepath.Join(dir, path)
	}
	return filepath.Clean(path)
}

func scalar(v any) string {
	if v == nil {
		return ""
	}
	return fmt.Sprint(v)
}

func toAny(list []string) []any {
	out := make([]any, len(list))
	for i, v := range list {
		out[i] = v
	}
	return out
}

// toMapping turns a list of name=value entries into a mapping. A name alone
// gets the value missing.
func toMapping(m object, key string, missing any) error {
	switch v := m[key].(type) {
	case nil:
		delete(m, key)
	case []any:
		out := object{}
		for _, item := range v {
			name, value, found := strings.Cut(scalar(item), "=")
			out[name] = value
			if !found {
				out[name] = missing
			}
		}
		m[key] = out
	case object:
		for name, value := range v {
			switch value.(type) {
			case nil:
				v[name] = missing
			case object, []any:
				return fmt.Errorf("%s.%s must be a value", key, name)
			default:
				v[name] = scalar(value)
			}
		}
	default:
		return fmt.Errorf("%s must be a list or a mapping", key)
	}
	return nil
}

func envFiles(v any, dir string) ([]any, error) {
	list, ok := v.([]any)
	if !ok {
		list = []any{v}
	}
	out := make([]any, 0, len(list))
	for _, item := range list {
		entry, long := item.(object)
		if !long {
			entry = object{"path": item}
		}
		path, ok := entry["path"].(string)
		if !ok {
			return nil, errors.New("env_file needs a path")
		}
		entry["path"] = resolvePath(dir, path)
		if _, ok := entry["required"]; !ok {
			entry["required"] = true
		}
		out = append(out, entry)
	}
	return out, nil
}

func dependencies(s object) error {
	if list, ok := s["depends_on"].([]any); ok {
		out := object{}
		for _, name := range list {
			out[scalar(name)] = object{}
		}
		s["depends_on"] = out
	}
	deps, ok := s["depends_on"].(object)
	if !ok {
		return nil
	}
	for name, v := range deps {
		dep, ok := v.(object)
		if v == nil {
			dep, ok = object{}, true
			deps[name] = dep
		}
		if !ok {
			return fmt.Errorf("depends_on.%s must be a mapping", name)
		}
		if _, ok := dep["condition"]; !ok {
			dep["condition"] = types.ServiceStarted
		}
		if _, ok := dep["required"]; !ok {
			dep["required"] = true
		}
	}
	return nil
}

func extraHosts(s object) error {
	switch v := s["extra_hosts"].(type) {
	case nil:
		delete(s, "extra_hosts")
	case []any:
		for i, item := range v {
			host := scalar(item)
			if name, address, found := strings.Cut(host, "="); found {
				host = name + ":" + address
			}
			v[i] = host
		}
	case object:
		var out []string
		for name, addresses := range v {
			list, ok := addresses.([]any)
			if !ok {
				list = []any{addresses}
			}
			for _, address := range list {
				out = append(out, name+":"+scalar(address))
			}
		}
		slices.Sort(out)
		s["extra_hosts"] = toAny(out)
	default:
		return errors.New("extra_hosts must be a list or a mapping")
	}
	return nil
}

func ports(s object) error {
	if list, ok := s["expose"].([]any); ok {
		for i, v := range list {
			list[i] = scalar(v)
		}
	}
	list, ok := s["ports"].([]any)
	if !ok {
		return nil
	}
	var out []any
	for _, item := range list {
		if long, ok := item.(object); ok {
			if published, ok := long["published"]; ok {
				long["published"] = scalar(published)
			}
			for key := range long {
				// name and app_protocol only describe the port.
				if key == "name" || key == "app_protocol" {
					delete(long, key)
				}
			}
			if mode, ok := long["mode"]; ok {
				if mode != "host" && mode != "ingress" {
					return fmt.Errorf("ports: unknown mode %v", mode)
				}
				delete(long, "mode")
			}
			if _, ok := long["protocol"]; !ok {
				long["protocol"] = "tcp"
			}
			out = append(out, long)
			continue
		}
		parsed, err := parsePort(scalar(item))
		if err != nil {
			return err
		}
		out = append(out, parsed...)
	}
	s["ports"] = out
	return nil
}

// parsePort reads [[ip:]published:]target[/protocol], where ports may be ranges.
func parsePort(spec string) ([]any, error) {
	invalid := fmt.Errorf("ports: invalid %q", spec)

	rest, protocol, found := strings.Cut(spec, "/")
	if !found {
		protocol = "tcp"
	}
	var ip, published string
	target := rest
	if i := strings.LastIndexByte(rest, ':'); i >= 0 {
		published, target = rest[:i], rest[i+1:]
		if j := strings.LastIndexByte(published, ':'); j >= 0 {
			ip, published = strings.Trim(published[:j], "[]"), published[j+1:]
		}
	}

	first, last, ok := portRange(target)
	if !ok {
		return nil, invalid
	}
	from, to := 0, 0
	if published != "" {
		if from, to, ok = portRange(published); !ok || to-from != last-first {
			return nil, invalid
		}
	}

	var out []any
	for i := range last - first + 1 {
		port := object{"target": first + i}
		if published != "" {
			port["published"] = strconv.Itoa(from + i)
		}
		if ip != "" {
			port["host_ip"] = ip
		}
		port["protocol"] = protocol
		out = append(out, port)
	}
	return out, nil
}

func portRange(s string) (int, int, bool) {
	a, b, found := strings.Cut(s, "-")
	if !found {
		b = a
	}
	first, err1 := strconv.ParseUint(a, 10, 16)
	last, err2 := strconv.ParseUint(b, 10, 16)
	return int(first), int(last), err1 == nil && err2 == nil && first > 0 && last >= first
}

func mounts(s object, dir string) error {
	list, ok := s["volumes"].([]any)
	if !ok {
		return nil
	}
	for i, item := range list {
		if long, ok := item.(object); ok {
			if source, ok := long["source"].(string); ok && long["type"] == types.MountBind {
				long["source"] = resolvePath(dir, source)
			}
			delete(long, "consistency")
			continue
		}
		mount, err := parseMount(scalar(item), dir)
		if err != nil {
			return err
		}
		list[i] = mount
	}
	return nil
}

// parseMount reads [source:]target[:options].
func parseMount(spec, dir string) (object, error) {
	parts := strings.Split(spec, ":")
	if len(parts) > 3 || slices.Contains(parts, "") {
		return nil, fmt.Errorf("volumes: invalid %q", spec)
	}
	if len(parts) == 1 {
		return object{"type": types.MountVolume, "target": parts[0]}, nil
	}

	source := parts[0]
	mount := object{"type": types.MountVolume, "source": source, "target": parts[1]}
	bind, volume := object{}, object{}
	if strings.HasPrefix(source, "/") || strings.HasPrefix(source, ".") || strings.HasPrefix(source, "~") {
		mount["type"], mount["source"] = types.MountBind, resolvePath(dir, source)
		bind["create_host_path"] = true
	}

	if len(parts) == 3 {
		for _, option := range strings.Split(parts[2], ",") {
			switch option {
			case "ro":
				mount["read_only"] = true
			case "rw", "cached", "delegated", "consistent":
			case "z", "Z":
				bind["selinux"] = option
			case "nocopy":
				volume["nocopy"] = true
			case "private", "rprivate", "shared", "rshared", "slave", "rslave":
				bind["propagation"] = option
			default:
				return nil, fmt.Errorf("volumes: unknown option %q", option)
			}
		}
	}
	if mount["type"] == types.MountBind {
		mount["bind"] = bind
		if len(volume) > 0 {
			return nil, errors.New("volumes: nocopy applies to named volumes")
		}
	} else if len(volume) > 0 {
		mount["volume"] = volume
	}
	if mount["type"] == types.MountVolume && len(bind) > 0 {
		// SELinux labels apply to volumes as well.
		mount["bind"] = bind
	}
	return mount, nil
}

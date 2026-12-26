// Package loader reads Compose files into a validated project.
package loader

import (
	"bytes"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"maps"
	"os"
	"path/filepath"
	"slices"
	"strings"

	"go.yaml.in/yaml/v3"

	"github.com/codifystudios/podkit/compose/types"
)

// Options selects what to load. The zero value loads the Compose file of the
// working directory.
type Options struct {
	// Files are merged in order. Empty looks for compose.yaml and the legacy
	// names in Dir, plus an override file.
	Files []string
	// Dir is the project directory. Empty means the directory of the first
	// file, or the working directory.
	Dir string
	// Name overrides the project name.
	Name string
	// Profiles activates services. COMPOSE_PROFILES applies if empty.
	Profiles []string
	// EnvFiles replace the .env file of the project directory.
	EnvFiles []string
	// Environment replaces the process environment if not nil.
	Environment map[string]string
}

var defaultFiles = []string{"compose.yaml", "compose.yml", "docker-compose.yaml", "docker-compose.yml"}

// Load reads, merges and validates the files of a project.
func Load(opts Options) (*types.Project, error) {
	files, dir, err := findFiles(opts)
	if err != nil {
		return nil, err
	}
	process := Lookup(os.LookupEnv)
	if opts.Environment != nil {
		process = func(name string) (string, bool) {
			v, ok := opts.Environment[name]
			return v, ok
		}
	}
	lookup, err := environment(process, opts.EnvFiles, dir)
	if err != nil {
		return nil, err
	}
	name, err := projectName(files, opts.Name, dir, lookup)
	if err != nil {
		return nil, err
	}

	// Files may refer to the name they end up with.
	l := &loader{lookup: func(key string) (string, bool) {
		if key == "COMPOSE_PROJECT_NAME" {
			return name, true
		}
		return lookup(key)
	}}
	doc := object{}
	for _, file := range files {
		next, err := l.file(file, dir, nil)
		if err != nil {
			return nil, err
		}
		doc = merge("", doc, next).(object)
	}

	project, err := decode(doc)
	if err != nil {
		return nil, err
	}
	project.Dir, project.Name = dir, name

	profiles := opts.Profiles
	if len(profiles) == 0 {
		if v, ok := lookup("COMPOSE_PROFILES"); ok && v != "" {
			profiles = strings.Split(v, ",")
		}
	}
	if err := selectProfiles(project, profiles); err != nil {
		return nil, err
	}
	if err := applyEnvFiles(project, lookup); err != nil {
		return nil, err
	}
	if err := resolveSecrets(project, lookup); err != nil {
		return nil, err
	}
	return project, validate(project)
}

func findFiles(opts Options) ([]string, string, error) {
	dir := opts.Dir
	if dir == "" && len(opts.Files) > 0 {
		dir = filepath.Dir(opts.Files[0])
	}
	if dir == "" {
		dir = "."
	}
	dir, err := filepath.Abs(dir)
	if err != nil {
		return nil, "", err
	}
	if len(opts.Files) > 0 {
		return opts.Files, dir, nil
	}

	for _, name := range defaultFiles {
		path := filepath.Join(dir, name)
		if _, err := os.Stat(path); err != nil {
			continue
		}
		files := []string{path}
		ext := filepath.Ext(name)
		override := filepath.Join(dir, strings.TrimSuffix(name, ext)+".override"+ext)
		if _, err := os.Stat(override); err == nil {
			files = append(files, override)
		}
		return files, dir, nil
	}
	return nil, "", fmt.Errorf("no Compose file in %s", dir)
}

// environment prefers the variables of process over the .env files.
func environment(process Lookup, files []string, dir string) (Lookup, error) {
	optional := len(files) == 0
	if optional {
		files = []string{filepath.Join(dir, ".env")}
	}
	values := map[string]string{}
	for _, file := range files {
		env, err := readEnv(file, process)
		if optional && errors.Is(err, fs.ErrNotExist) {
			continue
		}
		if err != nil {
			return nil, err
		}
		maps.Copy(values, env)
	}

	return func(name string) (string, bool) {
		if v, ok := process(name); ok {
			return v, true
		}
		v, ok := values[name]
		return v, ok
	}, nil
}

type loader struct {
	lookup Lookup
}

// parse reads one file, interpolates it and drops extension fields.
func (l *loader) parse(path string) (object, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	var node yaml.Node
	decoder := yaml.NewDecoder(bytes.NewReader(data))
	if err := decoder.Decode(&node); err != nil && !errors.Is(err, io.EOF) {
		return nil, fmt.Errorf("%s: %w", path, err)
	}
	if err := decoder.Decode(&yaml.Node{}); !errors.Is(err, io.EOF) {
		return nil, fmt.Errorf("%s: only one YAML document is supported", path)
	}
	if err := interpolateNode(&node, l.lookup); err != nil {
		return nil, fmt.Errorf("%s: %w", path, err)
	}
	doc := object{}
	if node.Kind != 0 {
		if err := node.Decode(&doc); err != nil {
			return nil, fmt.Errorf("%s: %w", path, err)
		}
	}
	if err := stripExtensions(doc, ""); err != nil {
		return nil, fmt.Errorf("%s: %w", path, err)
	}
	// version is obsolete and has no meaning.
	delete(doc, "version")
	return doc, nil
}

// stripExtensions removes x- keys, except where keys are user chosen names.
func stripExtensions(m object, parent string) error {
	named := slices.Contains([]string{"services", "networks", "volumes", "secrets", "configs",
		"environment", "labels", "annotations", "args", "driver_opts", "sysctls", "options"}, parent)
	for key, value := range m {
		if !named && strings.HasPrefix(key, "x-") {
			delete(m, key)
			continue
		}
		switch v := value.(type) {
		case object:
			if err := stripExtensions(v, key); err != nil {
				return err
			}
		case []any:
			for _, item := range v {
				if o, ok := item.(object); ok {
					if err := stripExtensions(o, key); err != nil {
						return err
					}
				}
			}
		case map[any]any:
			return fmt.Errorf("%s: keys must be strings", key)
		}
	}
	return nil
}

// file loads one file with its includes and extends.
func (l *loader) file(path, dir string, including []string) (object, error) {
	path, err := filepath.Abs(path)
	if err != nil {
		return nil, err
	}
	if slices.Contains(including, path) {
		return nil, fmt.Errorf("%s includes itself", path)
	}
	doc, err := l.parse(path)
	if err != nil {
		return nil, err
	}

	include := doc["include"]
	delete(doc, "include")
	if err := normalize(doc, dir, l.lookup); err != nil {
		return nil, fmt.Errorf("%s: %w", path, err)
	}
	if err := l.extends(doc, path); err != nil {
		return nil, fmt.Errorf("%s: %w", path, err)
	}
	if include == nil {
		return doc, nil
	}

	list, ok := include.([]any)
	if !ok {
		return nil, fmt.Errorf("%s: include must be a list", path)
	}
	for _, item := range list {
		included, err := l.include(item, dir, append(including, path))
		if err != nil {
			return nil, err
		}
		for _, section := range []string{"services", "networks", "volumes", "secrets", "configs"} {
			for name := range asObject(included[section]) {
				if _, ok := asObject(doc[section])[name]; ok {
					return nil, fmt.Errorf("%s: %s.%s is defined twice", path, section, name)
				}
			}
		}
		delete(included, "name")
		doc = merge("", doc, included).(object)
	}
	return doc, nil
}

func asObject(v any) object {
	o, _ := v.(object)
	return o
}

func (l *loader) include(item any, dir string, including []string) (object, error) {
	entry, long := item.(object)
	if !long {
		entry = object{"path": item}
	}
	for key := range entry {
		if key != "path" && key != "project_directory" && key != "env_file" {
			return nil, fmt.Errorf("include: unsupported key %q", key)
		}
	}
	paths, ok := entry["path"].([]any)
	if !ok {
		paths = []any{entry["path"]}
	}

	first := resolvePath(dir, scalar(paths[0]))
	project := filepath.Dir(first)
	if v, ok := entry["project_directory"].(string); ok {
		project = resolvePath(dir, v)
	}
	var files []string
	if v, ok := entry["env_file"]; ok {
		list, ok := v.([]any)
		if !ok {
			list = []any{v}
		}
		for _, file := range list {
			files = append(files, resolvePath(dir, scalar(file)))
		}
	}
	// The including project overrides the variables of the included one.
	lookup, err := environment(l.lookup, files, project)
	if err != nil {
		return nil, err
	}
	sub := &loader{lookup: lookup}

	doc := object{}
	for _, path := range paths {
		next, err := sub.file(resolvePath(dir, scalar(path)), project, including)
		if err != nil {
			return nil, err
		}
		doc = merge("", doc, next).(object)
	}
	return doc, nil
}

// extends replaces every service that extends another with the merge of both.
func (l *loader) extends(doc object, path string) error {
	services := asObject(doc["services"])
	for _, name := range slices.Sorted(maps.Keys(services)) {
		if _, err := l.extend(services, path, name, nil); err != nil {
			return err
		}
	}
	return nil
}

// extend resolves one service of the file at path. seen holds the services that
// led here, across files.
func (l *loader) extend(services object, path, name string, seen []string) (object, error) {
	service := asObject(services[name])
	spec, ok := service["extends"].(object)
	if !ok {
		return service, nil
	}
	for key := range spec {
		if key != "service" && key != "file" {
			return nil, fmt.Errorf("services.%s: unsupported key extends.%s", name, key)
		}
	}
	id := path + "#" + name
	if slices.Contains(seen, id) {
		return nil, fmt.Errorf("services.%s: extends is circular", name)
	}
	seen = append(seen, id)

	target := scalar(spec["service"])
	from, others := path, services
	if file, ok := spec["file"].(string); ok && file != path {
		other, err := l.parse(file)
		if err != nil {
			return nil, err
		}
		if err := normalize(other, filepath.Dir(file), l.lookup); err != nil {
			return nil, fmt.Errorf("%s: %w", file, err)
		}
		from, others = file, asObject(other["services"])
	}
	base, err := l.extend(others, from, target, seen)
	if err != nil {
		return nil, err
	}
	if base == nil {
		return nil, fmt.Errorf("services.%s: extends unknown service %q", name, target)
	}

	delete(service, "extends")
	merged := merge("", base, service).(object)
	services[name] = merged
	return merged, nil
}

// decode rejects every key the model does not know.
func decode(doc object) (*types.Project, error) {
	data, err := yaml.Marshal(doc)
	if err != nil {
		return nil, err
	}
	project := &types.Project{}
	decoder := yaml.NewDecoder(bytes.NewReader(data))
	decoder.KnownFields(true)
	if err := decoder.Decode(project); err != nil && !errors.Is(err, io.EOF) {
		return nil, unsupported(err)
	}
	return project, nil
}

// unsupported rewords the errors of unknown fields.
func unsupported(err error) error {
	var typeError *yaml.TypeError
	if !errors.As(err, &typeError) {
		return err
	}
	var errs []error
	for _, message := range typeError.Errors {
		// The line numbers refer to the merged document.
		if _, rest, ok := strings.Cut(message, ": "); ok {
			message = rest
		}
		if field, rest, ok := strings.Cut(strings.TrimPrefix(message, "field "), " not found in type "); ok {
			message = fmt.Sprintf("unsupported key %q in %s", field, strings.TrimPrefix(rest, "types."))
		}
		errs = append(errs, errors.New(message))
	}
	return errors.Join(errs...)
}

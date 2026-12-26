package compose

import (
	"archive/tar"
	"bufio"
	"bytes"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"maps"
	"os"
	"path"
	"path/filepath"
	"regexp"
	"slices"
	"strings"

	"github.com/codifystudios/podkit/compose/types"
)

func isRemote(s string) bool {
	return strings.Contains(s, "://") || strings.HasPrefix(s, "git@")
}

// archive packs a build context.
type archive struct {
	build *types.Build
	// extra files are added to the context.
	extra map[string][]byte
}

func newArchive(b *types.Build) *archive {
	return &archive{build: b, extra: map[string][]byte{}}
}

// The names of the files that are added to a context.
const (
	inlineContainerfile = ".podkit-containerfile"
	secretPrefix        = ".podkit-secret-"
)

// containerfile returns the path of the Containerfile within the archive. It is
// added on its own, as it may be ignored or outside the context.
func (a *archive) containerfile() (string, error) {
	if a.build.DockerfileInline != "" {
		a.extra[inlineContainerfile] = []byte(a.build.DockerfileInline)
		return inlineContainerfile, nil
	}

	candidates := []string{"Containerfile", "Dockerfile"}
	if a.build.Dockerfile != "" {
		candidates = []string{a.build.Dockerfile}
	}
	for _, name := range candidates {
		if !filepath.IsAbs(name) {
			name = filepath.Join(a.build.Context, name)
		}
		data, err := os.ReadFile(name)
		if errors.Is(err, fs.ErrNotExist) && a.build.Dockerfile == "" {
			continue
		}
		if err != nil {
			return "", err
		}
		a.extra[inlineContainerfile] = data
		return inlineContainerfile, nil
	}
	return "", fmt.Errorf("no Containerfile or Dockerfile in %s", a.build.Context)
}

// stream returns the context as TAR. The reader must be closed.
func (a *archive) stream() io.ReadCloser {
	reader, writer := io.Pipe()
	go func() {
		writer.CloseWithError(a.write(writer))
	}()
	return reader
}

func (a *archive) write(w io.Writer) error {
	ignored, err := ignoreRules(a.build.Context)
	if err != nil {
		return err
	}
	out := tar.NewWriter(w)

	err = filepath.WalkDir(a.build.Context, func(file string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		relative, err := filepath.Rel(a.build.Context, file)
		if err != nil || relative == "." {
			return err
		}
		relative = filepath.ToSlash(relative)
		if ignored.match(relative) {
			// An exception may bring back a file below.
			if d.IsDir() && !ignored.negates {
				return fs.SkipDir
			}
			return nil
		}
		return addFile(out, file, relative, d)
	})
	if err != nil {
		return err
	}

	for _, name := range slices.Sorted(maps.Keys(a.extra)) {
		header := &tar.Header{Name: name, Mode: 0o600, Size: int64(len(a.extra[name])), Typeflag: tar.TypeReg}
		if err := out.WriteHeader(header); err != nil {
			return err
		}
		if _, err := out.Write(a.extra[name]); err != nil {
			return err
		}
	}
	return out.Close()
}

func addFile(out *tar.Writer, file, name string, d fs.DirEntry) error {
	info, err := d.Info()
	if err != nil {
		return err
	}
	var link string
	switch {
	case info.Mode()&fs.ModeSymlink != 0:
		if link, err = os.Readlink(file); err != nil {
			return err
		}
	case !info.Mode().IsRegular() && !info.IsDir():
		return nil // Sockets and devices are not part of an image.
	}

	header, err := tar.FileInfoHeader(info, link)
	if err != nil {
		return err
	}
	header.Name = name
	header.Uid, header.Gid, header.Uname, header.Gname = 0, 0, "", ""
	if info.IsDir() {
		header.Name += "/"
	}
	if err := out.WriteHeader(header); err != nil || !info.Mode().IsRegular() {
		return err
	}
	content, err := os.Open(file)
	if err != nil {
		return err
	}
	defer content.Close()
	_, err = io.Copy(out, content)
	return err
}

type ignoreRule struct {
	pattern *regexp.Regexp
	negate  bool
}

type ignoreList struct {
	rules   []ignoreRule
	negates bool
}

// match applies the rules in order; the last matching one decides. A rule that
// matches a directory also covers its content.
func (l ignoreList) match(name string) bool {
	ignored := false
	for _, rule := range l.rules {
		for part := name; part != "."; part = path.Dir(part) {
			if rule.pattern.MatchString(part) {
				ignored = !rule.negate
				break
			}
		}
	}
	return ignored
}

// ignoreRules reads .containerignore or .dockerignore.
func ignoreRules(dir string) (ignoreList, error) {
	var list ignoreList
	for _, name := range []string{".containerignore", ".dockerignore"} {
		data, err := os.ReadFile(filepath.Join(dir, name))
		if errors.Is(err, fs.ErrNotExist) {
			continue
		}
		if err != nil {
			return list, err
		}
		scanner := bufio.NewScanner(bytes.NewReader(data))
		for scanner.Scan() {
			line := strings.TrimSpace(scanner.Text())
			if line == "" || strings.HasPrefix(line, "#") {
				continue
			}
			line, negate := strings.CutPrefix(line, "!")
			line = strings.TrimPrefix(path.Clean(strings.TrimSpace(line)), "/")
			pattern, err := globPattern(line)
			if err != nil {
				return list, fmt.Errorf("%s: invalid pattern %q", name, line)
			}
			list.rules = append(list.rules, ignoreRule{pattern, negate})
			list.negates = list.negates || negate
		}
		return list, scanner.Err()
	}
	return list, nil
}

// globPattern translates *, ?, [..] and ** into a regular expression.
func globPattern(glob string) (*regexp.Regexp, error) {
	var out strings.Builder
	out.WriteByte('^')
	for i := 0; i < len(glob); i++ {
		switch c := glob[i]; c {
		case '*':
			switch {
			case strings.HasPrefix(glob[i:], "**/"):
				out.WriteString("(.*/)?")
				i += 2
			case strings.HasPrefix(glob[i:], "**"):
				out.WriteString(".*")
				i++
			default:
				out.WriteString("[^/]*")
			}
		case '?':
			out.WriteString("[^/]")
		case '[':
			end := strings.IndexByte(glob[i:], ']')
			if end < 0 {
				return nil, errors.New("unterminated class")
			}
			out.WriteString(glob[i : i+end+1])
			i += end
		default:
			out.WriteString(regexp.QuoteMeta(string(c)))
		}
	}
	out.WriteByte('$')
	return regexp.Compile(out.String())
}

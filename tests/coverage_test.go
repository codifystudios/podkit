package podkit_test

import (
	"context"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"reflect"
	"regexp"
	"strconv"
	"strings"
	"sync"
	"testing"

	"github.com/codifystudios/podkit/client"
)

var (
	row     = regexp.MustCompile("(?m)^\\| `([A-Z]+) ([^`]+)` \\| done \\|$")
	totals  = regexp.MustCompile(`(?m)^\| (\d+) \| (\d+) \| (\d+) \| (\d+) \|$`)
	version = regexp.MustCompile(`^/v[0-9.]+`)
	holder  = regexp.MustCompile(`\\\{[^}]*\\\}`)
)

// recorder collects the requests the client sends.
type recorder struct {
	mu   sync.Mutex
	seen map[string]string
	call string
}

func (r *recorder) ServeHTTP(w http.ResponseWriter, req *http.Request) {
	r.mu.Lock()
	defer r.mu.Unlock()
	path := version.ReplaceAllString(req.URL.EscapedPath(), "")
	// The counting rules of the document: HEAD variants are not counted and
	// /_ping is an alias.
	if path == "/_ping" {
		path = "/libpod/_ping"
	}
	if req.Method != http.MethodHead {
		r.seen[req.Method+" "+path] = r.call
	}
	_, _ = io.WriteString(w, "{}")
}

// fill builds an argument that passes the client's validation.
func fill(t reflect.Type, depth int) reflect.Value {
	v := reflect.New(t).Elem()
	switch {
	case t == reflect.TypeFor[context.Context]():
		v.Set(reflect.ValueOf(context.Background()))
	case t == reflect.TypeFor[io.Reader]():
		v.Set(reflect.ValueOf(strings.NewReader("x")))
	case t.Kind() == reflect.String:
		v.SetString("x")
	case t.Kind() == reflect.Slice && depth < 3:
		v.Set(reflect.Append(v, fill(t.Elem(), depth+1)))
	case t.Kind() == reflect.Struct:
		for i := range t.NumField() {
			field := t.Field(i)
			switch {
			case !field.IsExported():
			case field.Name == "Confirm":
				v.Field(i).SetBool(true)
			case depth < 2 && (field.Name == "Name" || field.Name == "Content" || field.Name == "Repository" || field.Name == "Image" || field.Name == "Cmd" || field.Name == "Signal"):
				v.Field(i).Set(fill(field.Type, depth+1))
			}
		}
	}
	return v
}

func TestCoverageDocument(t *testing.T) {
	data, err := os.ReadFile("../docs/COVERAGE.md")
	if err != nil {
		t.Fatal(err)
	}
	rows := row.FindAllStringSubmatch(string(data), -1)

	sum := totals.FindStringSubmatch(string(data))
	if sum == nil {
		t.Fatal("summary row not found")
	}
	number := func(i int) int { n, _ := strconv.Atoi(sum[i]); return n }
	if number(1) != len(rows) || number(1)+number(2)+number(3) != number(4) {
		t.Errorf("summary %q does not match %d done rows", sum[0], len(rows))
	}

	rec := &recorder{seen: map[string]string{}}
	server := httptest.NewServer(rec)
	defer server.Close()
	cli, err := client.New(client.WithHost(server.URL))
	if err != nil {
		t.Fatal(err)
	}
	invoke(cli, rec)

	matched := map[string]bool{}
	for request, call := range rec.seen {
		found := false
		for _, r := range rows {
			pattern := "^" + r[1] + " " + holder.ReplaceAllString(regexp.QuoteMeta(r[2]), "[^/]+") + "$"
			if regexp.MustCompile(pattern).MatchString(request) {
				found, matched[r[1]+" "+r[2]] = true, true
			}
		}
		if !found {
			t.Errorf("%s sends %q, which is not listed as done", call, request)
		}
	}
	for _, r := range rows {
		if !matched[r[1]+" "+r[2]] {
			t.Errorf("%s %s is listed as done, but no method sends it", r[1], r[2])
		}
	}
}

// invoke calls every method of the client and its sub-clients.
func invoke(cli *client.Client, rec *recorder) {
	root := reflect.ValueOf(cli)
	targets := []reflect.Value{root}
	for i := range root.NumMethod() {
		m := root.Method(i)
		if m.Type().NumIn() == 0 && m.Type().NumOut() == 1 && m.Type().Out(0).Kind() == reflect.Pointer {
			targets = append(targets, m.Call(nil)[0])
		}
	}

	for _, target := range targets {
		for i := range target.NumMethod() {
			m := target.Method(i)
			name := target.Type().Elem().PkgPath() + "." + target.Type().Method(i).Name
			if m.Type().NumIn() == 0 || m.Type().In(0) != reflect.TypeFor[context.Context]() {
				continue
			}
			rec.mu.Lock()
			rec.call = name
			rec.mu.Unlock()

			var args []reflect.Value
			for n := range m.Type().NumIn() {
				if m.Type().IsVariadic() && n == m.Type().NumIn()-1 {
					break
				}
				args = append(args, fill(m.Type().In(n), 0))
			}
			results := m.Call(args)
			for _, result := range results {
				if closer, ok := result.Interface().(io.Closer); ok && !result.IsNil() {
					_ = closer.Close()
				}
			}
		}
	}
}

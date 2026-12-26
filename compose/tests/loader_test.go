package compose_test

import (
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/codifystudios/podkit/compose/loader"
	"github.com/codifystudios/podkit/compose/types"
)

func write(t *testing.T, files map[string]string) string {
	t.Helper()

	dir := t.TempDir()
	for name, content := range files {
		path := filepath.Join(dir, name)
		if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(path, []byte(content), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	return dir
}

func load(t *testing.T, opts loader.Options, files map[string]string) (*types.Project, error) {
	t.Helper()

	opts.Dir = write(t, files)
	for i, file := range opts.Files {
		opts.Files[i] = filepath.Join(opts.Dir, file)
	}
	if opts.Environment == nil {
		opts.Environment = map[string]string{}
	}
	return loader.Load(opts)
}

func mustLoad(t *testing.T, opts loader.Options, files map[string]string) *types.Project {
	t.Helper()

	project, err := load(t, opts, files)
	if err != nil {
		t.Fatal(err)
	}
	return project
}

func TestInterpolate(t *testing.T) {
	lookup := func(name string) (string, bool) {
		v, ok := map[string]string{"A": "a", "EMPTY": ""}[name]
		return v, ok
	}
	for in, want := range map[string]string{
		"$A ${A} $$A $":                 "a a $A $",
		"${B-x} ${EMPTY-x} ${EMPTY:-x}": "x  x",
		"${A+y} ${EMPTY+y} ${EMPTY:+y}": "y y ",
		"${B:-${A}-z}":                  "a-z",
		"${A?m} $1":                     "a $1",
	} {
		if got, err := loader.Interpolate(in, lookup); err != nil || got != want {
			t.Errorf("Interpolate(%q) = %q, %v, want %q", in, got, err, want)
		}
	}
	for _, in := range []string{"${B?missing}", "${EMPTY:?missing}", "${A", "${}", "${A!}", "${A:}"} {
		if got, err := loader.Interpolate(in, lookup); err == nil {
			t.Errorf("Interpolate(%q) = %q", in, got)
		}
	}
}

func TestShortForms(t *testing.T) {
	p := mustLoad(t, loader.Options{}, map[string]string{"compose.yaml": `
version: "3"
x-shared: &shared
  restart: always
services:
  web:
    <<: *shared
    image: nginx
    command: sh -c 'echo "a b"'
    ports:
      - 80
      - "127.0.0.1:8080-8081:8080-8081/udp"
      - "[::1]:53:53"
      - {target: 9, published: 9000}
    volumes:
      - ./html:/usr/share/nginx/html:ro,Z
      - data:/data:nocopy
      - /cache
    depends_on: [db]
    networks: [front]
    extra_hosts: {a: 10.0.0.1}
    healthcheck: {test: "true", interval: 2s}
    ulimits: {nofile: 100}
    mem_limit: 1.5g
    cpus: "0.5"
  db:
    image: postgres
    environment: [A=1, B]
    labels: [k=v]
networks: {front: }
volumes: {data: }
`})

	web := p.Services["web"]
	if !slices.Equal(web.Command, []string{"sh", "-c", `echo "a b"`}) || web.Restart != "always" {
		t.Errorf("command = %q, restart = %q", web.Command, web.Restart)
	}
	wantPorts := []types.Port{
		{Target: 80, Protocol: "tcp"},
		{Target: 8080, Published: "8080", HostIP: "127.0.0.1", Protocol: "udp"},
		{Target: 8081, Published: "8081", HostIP: "127.0.0.1", Protocol: "udp"},
		{Target: 53, Published: "53", HostIP: "::1", Protocol: "tcp"},
		{Target: 9, Published: "9000", Protocol: "tcp"},
	}
	if !slices.Equal(web.Ports, wantPorts) {
		t.Errorf("ports = %+v", web.Ports)
	}
	v := web.Volumes
	if len(v) != 3 || v[0].Type != types.MountBind || v[0].Source != filepath.Join(p.Dir, "html") ||
		!bool(v[0].ReadOnly) || v[0].Bind.SELinux != "Z" || v[1].Type != types.MountVolume ||
		!bool(v[1].Volume.NoCopy) || v[2].Source != "" {
		t.Errorf("volumes = %+v", v)
	}
	if web.DependsOn["db"].Condition != types.ServiceStarted || !bool(web.DependsOn["db"].Required) {
		t.Errorf("depends_on = %+v", web.DependsOn)
	}
	if web.MemLimit != 3<<29 || web.CPUs != 0.5 || web.Ulimits["nofile"].Hard != 100 ||
		web.ExtraHosts[0] != "a:10.0.0.1" || web.Healthcheck.Test[0] != "CMD-SHELL" {
		t.Errorf("web = %+v", web)
	}
	db := p.Services["db"]
	if *db.Environment["A"] != "1" || db.Environment["B"] != nil || db.Labels["k"] != "v" {
		t.Errorf("db = %+v", db)
	}
	order, err := loader.Order(p)
	if err != nil || !slices.Equal(order, []string{"db", "web"}) {
		t.Errorf("order = %v, %v", order, err)
	}
}

func TestEnvironment(t *testing.T) {
	p := mustLoad(t, loader.Options{Environment: map[string]string{"TAG": "shell", "PASS": "p"}}, map[string]string{
		".env": "TAG=dotenv\nPORT=81\nQUOTED=\"a\\nb\" # c\nSINGLE='$TAG'\n",
		"compose.yaml": `
services:
  web:
    image: nginx:${TAG}
    ports: ["${PORT}:80"]
    cpu_shares: ${PORT}
    init: "${FLAG:-true}"
    env_file: [common.env, {path: missing.env, required: false}]
    environment:
      PASS:
      GONE:
      B: override
      Q: ${QUOTED}
      S: ${SINGLE}
`,
		"common.env": "export B=file\nC=${TAG}-c # comment\n",
	})

	web := p.Services["web"]
	env := map[string]string{}
	for k, v := range web.Environment {
		env[k] = *v
	}
	want := map[string]string{"PASS": "p", "B": "override", "C": "shell-c", "Q": "a\nb", "S": "$TAG"}
	for k, v := range want {
		if env[k] != v {
			t.Errorf("%s = %q, want %q", k, env[k], v)
		}
	}
	if _, ok := env["GONE"]; ok || web.Image != "nginx:shell" || web.CPUShares != 81 || !bool(*web.Init) {
		t.Errorf("web = %+v, env = %v", web, env)
	}
}

func TestMergeExtendsInclude(t *testing.T) {
	p := mustLoad(t, loader.Options{}, map[string]string{
		"compose.yaml": `
name: demo
include: [sub/compose.yaml]
services:
  web:
    extends: {file: base.yaml, service: app}
    ports: ["80:80"]
    environment: {B: "2"}
  worker:
    extends: web
    command: work
`,
		"compose.override.yaml": `
services:
  web:
    command: [serve]
    ports: ["80:80/tcp", "81:81"]
    environment: [A=override]
`,
		"base.yaml": `
services:
  app:
    image: base
    command: run
    environment: {A: "1"}
    volumes: ["./src:/src"]
`,
		"sub/compose.yaml": "services:\n  extra:\n    build: .\n",
	})

	web := p.Services["web"]
	if p.Name != "demo" || web.Image != "base" || !slices.Equal(web.Command, []string{"serve"}) ||
		len(web.Ports) != 2 || *web.Environment["A"] != "override" || *web.Environment["B"] != "2" {
		t.Errorf("web = %+v", web)
	}
	if got := web.Volumes[0].Source; got != filepath.Join(p.Dir, "src") {
		t.Errorf("source = %s", got)
	}
	if w := p.Services["worker"]; w.Image != "base" || !slices.Equal(w.Command, []string{"work"}) {
		t.Errorf("worker = %+v", w)
	}
	if got := p.Services["extra"].Build.Context; got != filepath.Join(p.Dir, "sub") {
		t.Errorf("context = %s", got)
	}
}

func TestProfiles(t *testing.T) {
	files := map[string]string{"compose.yaml": `
services:
  a: {image: a}
  debug: {image: d, profiles: [debug]}
`}
	if p := mustLoad(t, loader.Options{}, files); len(p.Services) != 1 {
		t.Errorf("services = %v", p.Services)
	}
	if p := mustLoad(t, loader.Options{Profiles: []string{"debug"}}, files); len(p.Services) != 2 {
		t.Errorf("services = %v", p.Services)
	}
}

func TestRejects(t *testing.T) {
	for want, content := range map[string]string{
		`unsupported key "cap_dorp"`:  "services: {a: {image: a, cap_dorp: [ALL]}}",
		`unsupported key "links"`:     "services: {a: {image: a, links: [b]}}",
		`unsupported key "models"`:    "services: {a: {image: a}}\nmodels: {}",
		`unsupported key "driver_opt`: "services: {a: {image: a}}\nvolumes: {v: {driver_optz: {}}}",
		"!reset is not supported":     "services: {a: {image: a, ports: !reset []}}",
		"needs image or build":        "services: {a: {}}",
		"dependency cycle":            "services: {a: {image: a, depends_on: [b]}, b: {image: b, depends_on: [a]}}",
		"unknown service c":           "services: {a: {image: a, depends_on: [c]}}",
		"undeclared volume":           "services: {a: {image: a, volumes: [\"v:/v\"]}}",
		"undeclared network":          "services: {a: {image: a, networks: [n]}}",
		"undeclared secret":           "services: {a: {image: a, secrets: [s]}}",
		"is circular":                 "services: {a: {image: a, extends: b}, b: {extends: a}}",
		"exactly one of":              "services: {a: {image: a}}\nsecrets: {s: {}}",
		"unknown option":              "services: {a: {image: a, volumes: [\"/a:/b:huge\"]}}",
		"ports: invalid":              "services: {a: {image: a, ports: [\"1-2:3\"]}}",
		"is required":                 "services: {a: {image: \"${NOPE:?}\"}}",
		"already defined":             "services: {a: {image: a, image: b}}",
		"invalid project name":        "name: Bad Name\nservices: {a: {image: a}}",
	} {
		_, err := load(t, loader.Options{}, map[string]string{"compose.yaml": content})
		if err == nil || !strings.Contains(err.Error(), want) {
			t.Errorf("%s: error = %v", want, err)
		}
	}
}

func TestValuesKeepTheirSpelling(t *testing.T) {
	p := mustLoad(t, loader.Options{Environment: map[string]string{"PASS": "0123", "NUL": "null", "TOKEN": "t"}}, map[string]string{
		".env": "DIR=ctx\nARG=from-dotenv\n",
		"compose.yaml": `
name: ${PASS:+pinned}
services:
  web:
    image: ${COMPOSE_PROJECT_NAME}/web
    build: {context: ., args: [ARG], secrets: [token]}
    environment:
      A: ${PASS}
      B: ${NUL}
      C: 1.10
      D: 0755
      E: null
    secrets: [{source: token, mode: 0440}, {source: token, target: two, mode: "0400"}]
    gpus: all
    entrypoint: []
secrets: {token: {environment: TOKEN}}
`,
	})

	web := p.Services["web"]
	env := web.Environment
	if *env["A"] != "0123" || *env["B"] != "null" || *env["C"] != "1.10" || *env["D"] != "0755" || env["E"] != nil {
		t.Errorf("environment = %v", env)
	}
	if web.Secrets[0].Mode != 0o440 || web.Secrets[1].Mode != 0o400 || p.Secrets["token"].Value != "t" {
		t.Errorf("secrets = %+v %+v", web.Secrets, p.Secrets)
	}
	if web.Image != "pinned/web" || web.Build.Args["ARG"] != "from-dotenv" || web.GPUs[0].Count != "all" ||
		web.Entrypoint == nil || len(web.Entrypoint) != 0 {
		t.Errorf("web = %+v", web)
	}
}

func TestExtendsAcrossFiles(t *testing.T) {
	_, err := load(t, loader.Options{}, map[string]string{
		"compose.yaml": "services: {a: {extends: {file: other.yaml, service: b}}}",
		"other.yaml":   "services: {b: {extends: {file: compose.yaml, service: a}}}",
	})
	if err == nil || !strings.Contains(err.Error(), "circular") {
		t.Errorf("error = %v", err)
	}

	_, err = load(t, loader.Options{}, map[string]string{
		"compose.yaml": "services: {a: {image: a, pid: \"service:x\"}}",
	})
	if err == nil || !strings.Contains(err.Error(), "unknown service x") {
		t.Errorf("error = %v", err)
	}

	_, err = load(t, loader.Options{}, map[string]string{
		"compose.yaml": "services: {a: {image: a}}\nsecrets: {s: {environment: NOPE}}",
	})
	if err == nil || !strings.Contains(err.Error(), "NOPE is not set") {
		t.Errorf("error = %v", err)
	}
}

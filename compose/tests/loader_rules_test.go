package compose_test

import (
	"reflect"
	"slices"
	"strings"
	"testing"

	"github.com/codifystudios/podkit/compose/loader"
	"github.com/codifystudios/podkit/compose/types"
)

func TestInvalidFiles(t *testing.T) {
	const app = "services:\n  app:\n    image: x\n"
	for name, tc := range map[string]struct {
		yaml string
		want string
	}{
		"section type":     {"services: [a]", "services must be a mapping"},
		"service type":     {"services:\n  app: text", "services.app must be a mapping"},
		"volume type":      {app + "volumes:\n  data: text", "volumes.data must be a mapping"},
		"volume labels":    {app + "volumes:\n  data: {labels: 1}", "labels must be a list or a mapping"},
		"nested label":     {app + "    labels: {a: [b]}", "labels.a must be a value"},
		"command quote":    {app + "    command: \"'open\"", "unterminated quote"},
		"entrypoint":       {app + "    entrypoint: 'a\\'", "unterminated quote"},
		"env file":         {app + "    env_file: [{required: false}]", "env_file needs a path"},
		"missing env file": {app + "    env_file: gone.env", "env_file:"},
		"depends type":     {app + "    depends_on: {db: text}", "depends_on.db must be a mapping"},
		"extra hosts":      {app + "    extra_hosts: text", "extra_hosts must be a list or a mapping"},
		"port text":        {app + "    ports: [a]", "ports: invalid"},
		"port range":       {app + "    ports: ['1-2:1-3']", "ports: invalid"},
		"port mode":        {app + "    ports: [{target: 1, mode: mesh}]", "unknown mode"},
		"mount parts":      {app + "    volumes: ['a:/b:ro:x']", "volumes: invalid"},
		"mount option":     {app + "    volumes: ['/a:/b:bogus']", "unknown option"},
		"mount nocopy":     {app + "    volumes: ['/a:/b:nocopy']", "nocopy applies to named volumes"},
		"include type":     {app + "include: a.yaml", "include must be a list"},
		"include key":      {app + "include: [{paths: a.yaml}]", "unsupported key"},
		"include missing":  {app + "include: [gone.yaml]", "gone.yaml"},
		"extends key":      {app + "  b:\n    extends: {services: app}", "unsupported key extends.services"},
		"extends unknown":  {app + "  b:\n    extends: nothing", "extends unknown service"},
		"two documents":    {app + "---\na: b", "only one YAML document"},
		"syntax":           {"services: [", "compose.yaml:"},
		"keys":             {app + "    environment: {a: b}\n    logging: {1: 2}", "keys must be strings"},
		"unknown key":      {app + "    imagine: x", `unsupported key "imagine"`},
		"project name":     {"name: Not Valid\n" + app, "invalid project name"},

		"no services":      {"volumes: {}", "no services"},
		"service name":     {"services:\n  'a b': {image: x}", "invalid service name"},
		"no image":         {"services:\n  app: {}", "needs image or build"},
		"container name":   {app + "    container_name: one\n    scale: 2", "one replica only"},
		"scale":            {app + "    scale: 2\n    deploy: {replicas: 3}", "differ"},
		"network mode":     {app + "    network_mode: host\n    networks: [default]", "excludes networks"},
		"unknown depends":  {app + "    depends_on: [db]", "unknown service db"},
		"condition":        {app + "  db: {image: x}\n  b: {image: x, depends_on: {db: {condition: soon}}}", "unknown condition"},
		"disabled health":  {app + "  db: {image: x, healthcheck: {disable: true}}\n  b: {image: x, depends_on: {db: {condition: service_healthy}}}", "healthcheck is disabled"},
		"namespace":        {app + "    pid: service:db", "namespace of unknown service db"},
		"volumes from":     {app + "    volumes_from: [db]", "volumes_from refers to unknown service db"},
		"build secret":     {"services:\n  app:\n    build: {context: ., secrets: [token]}", "undeclared secret token"},
		"gpu driver":       {app + "    gpus: [{driver: amd, count: all}]", "unsupported gpu driver"},
		"gpu count":        {app + "    gpus: [{count: '2'}]", "count all or device_ids"},
		"network":          {app + "    networks: [back]", "undeclared network back"},
		"volume":           {app + "    volumes: ['data:/d']", "undeclared volume data"},
		"bind source":      {app + "    volumes: [{type: bind, target: /d}]", "needs a source"},
		"mount type":       {app + "    volumes: [{type: nfs, target: /d}]", "unsupported mount type"},
		"mount target":     {app + "    volumes: [{type: tmpfs}]", "needs a target"},
		"secret":           {app + "    secrets: [token]", "undeclared secret token"},
		"config":           {app + "    configs: [app]", "undeclared config app"},
		"two sources":      {app + "secrets:\n  a: {file: x, content: y}", "exactly one of"},
		"no variable":      {app + "secrets:\n  a: {environment: GONE}", "variable GONE is not set"},
		"volume cycle":     {"services:\n  a: {image: x, volumes_from: [b]}\n  b: {image: x, volumes_from: [a]}", "dependency cycle"},
		"inactive depends": {app + "    depends_on: [db]\n  db: {image: x, profiles: [debug]}", "profile is not active"},
	} {
		_, err := load(t, loader.Options{}, map[string]string{"compose.yaml": tc.yaml})
		if err == nil || !strings.Contains(err.Error(), tc.want) {
			t.Errorf("%s: error = %v, want %q", name, err, tc.want)
		}
	}
}

func TestInvalidValues(t *testing.T) {
	for _, line := range []string{
		"scale: two", "cpus: many", "init: maybe", "mem_limit: lots", "mem_limit: -5m",
		"stop_grace_period: soon", "stop_grace_period: -1s",
		"secrets: [{source: a, mode: 99999}]",
	} {
		_, err := load(t, loader.Options{}, map[string]string{
			"compose.yaml": "services:\n  app:\n    image: x\n    " + line,
		})
		if err == nil {
			t.Errorf("%s was accepted", line)
		}
	}
}

func TestSizes(t *testing.T) {
	for in, want := range map[string]int64{
		"-1": -1, "0": 0, "512": 512, "1k": 1 << 10, "1.5KiB": 1536,
		"2mb": 2 << 20, "1GB": 1 << 30, "1t": 1 << 40, "10b": 10,
	} {
		if got, err := types.ParseSize(in); err != nil || got != want {
			t.Errorf("ParseSize(%q) = %d, %v, want %d", in, got, err, want)
		}
	}
	for _, in := range []string{"", "b", "k", "1x", "-2"} {
		if _, err := types.ParseSize(in); err == nil {
			t.Errorf("ParseSize(%q) was accepted", in)
		}
	}
}

func TestLongerShortForms(t *testing.T) {
	p := mustLoad(t, loader.Options{Environment: map[string]string{"SET": "yes"}}, map[string]string{
		"compose.yaml": `
services:
  app:
    image: x
    dns: 1.1.1.1
    tmpfs: /run
    gpus: all
    ulimits: {nofile: 5}
    extra_hosts: {db: [10.0.0.1, 10.0.0.2], cache: 10.0.0.3}
    ports: [{target: 80, published: 8080, name: web, mode: host}]
    volumes:
      - /data
      - data:/a:ro,nocopy
      - data:/b:z
      - ./src:/c:rshared,cached
      - {type: bind, source: src, target: /d, consistency: cached}
  built:
    build:
      context: https://example.com/repo.git
      args: [SET, UNSET, PLAIN=1]
      additional_contexts: {local: ./lib, remote: "docker-image://alpine"}
      extra_hosts: [a=1.2.3.4]
volumes: {data: }
`})

	app := p.Services["app"]
	if len(app.DNS) != 1 || len(app.Tmpfs) != 1 || len(app.GPUs) != 1 || app.Ulimits["nofile"].Hard != 5 {
		t.Errorf("app = %v %v %v %v", app.DNS, app.Tmpfs, app.GPUs, app.Ulimits)
	}
	if want := []string{"cache:10.0.0.3", "db:10.0.0.1", "db:10.0.0.2"}; !slices.Equal(app.ExtraHosts, want) {
		t.Errorf("extra hosts = %v", app.ExtraHosts)
	}
	if port := app.Ports[0]; port.Protocol != "tcp" || port.Published != "8080" {
		t.Errorf("port = %+v", port)
	}
	var targets []string
	for _, m := range app.Volumes {
		targets = append(targets, m.Type+" "+m.Target)
	}
	want := []string{"volume /data", "volume /a", "volume /b", "bind /c", "bind /d"}
	if !reflect.DeepEqual(targets, want) {
		t.Errorf("mounts = %v", targets)
	}
	if !bool(app.Volumes[1].ReadOnly) || app.Volumes[2].Bind.SELinux != "z" || app.Volumes[3].Bind.Propagation != "rshared" {
		t.Errorf("mount options = %+v", app.Volumes)
	}

	build := p.Services["built"].Build
	if build.Context != "https://example.com/repo.git" || len(build.Args) != 2 || build.Args["SET"] != "yes" {
		t.Errorf("build = %q %v", build.Context, build.Args)
	}
	if build.AdditionalContexts["remote"] != "docker-image://alpine" || !strings.HasSuffix(build.AdditionalContexts["local"], "/lib") {
		t.Errorf("contexts = %v", build.AdditionalContexts)
	}
}

func TestMergeRules(t *testing.T) {
	p := mustLoad(t, loader.Options{Files: []string{"a.yaml", "b.yaml"}}, map[string]string{
		"a.yaml": `
services:
  app:
    image: x
    command: [a, b]
    ports: ["8080:80"]
    volumes: [/one:/data]
    secrets: [{source: s, target: t}]
    env_file: [{path: a.env, required: false}]
secrets: {s: {content: v}, o: {content: w}}
`,
		"b.yaml": `
services:
  app:
    command: [c]
    ports: ["8080:80", "9090:90"]
    volumes: [/two:/data]
    secrets: [{source: o, target: t}, s]
    env_file: [{path: a.env, required: false}]
`})

	app := p.Services["app"]
	if !slices.Equal(app.Command, types.Words{"c"}) || len(app.Ports) != 2 || len(app.Volumes) != 1 {
		t.Errorf("app = %v %v %v", app.Command, app.Ports, app.Volumes)
	}
	if !strings.HasSuffix(app.Volumes[0].Source, "/two") {
		t.Errorf("volume = %+v", app.Volumes[0])
	}
	if len(app.Secrets) != 2 || app.Secrets[0].Source != "o" {
		t.Errorf("secrets = %+v", app.Secrets)
	}
}

func TestProjectNames(t *testing.T) {
	const app = "services:\n  app: {image: x}\n"
	for name, tc := range map[string]struct {
		opts loader.Options
		yaml string
		want string
	}{
		"option":   {loader.Options{Name: "chosen"}, "name: file\n" + app, "chosen"},
		"variable": {loader.Options{Environment: map[string]string{"COMPOSE_PROJECT_NAME": "env"}}, app, "env"},
		"file":     {loader.Options{Environment: map[string]string{"N": "from"}}, "name: ${N}-file\n" + app, "from-file"},
	} {
		if got := mustLoad(t, tc.opts, map[string]string{"compose.yaml": tc.yaml}).Name; got != tc.want {
			t.Errorf("%s: name = %q, want %q", name, got, tc.want)
		}
	}

	if _, err := loader.Load(loader.Options{Dir: t.TempDir()}); err == nil {
		t.Error("an empty directory was loaded")
	}
	if _, err := load(t, loader.Options{EnvFiles: []string{"gone"}}, map[string]string{"compose.yaml": app}); err == nil {
		t.Error("a missing env file was ignored")
	}
}

func TestEnvSyntax(t *testing.T) {
	p := mustLoad(t, loader.Options{Environment: map[string]string{"FROM": "outside"}}, map[string]string{
		"compose.yaml": "services:\n  app:\n    image: x\n    env_file: app.env\n",
		"app.env": "# comment\r\nexport A=1\r\nFROM\nGONE\nB=two words # note\n" +
			"C='${A}\nsecond'\nD=\"a\\tb \\\"q\\\" ${A}\"\nE=\n",
	})

	env := p.Services["app"].Environment
	for key, want := range map[string]string{
		"A": "1", "FROM": "outside", "B": "two words",
		"C": "${A}\nsecond", "D": "a\tb \"q\" 1", "E": "",
	} {
		if env[key] == nil || *env[key] != want {
			t.Errorf("%s = %v, want %q", key, env[key], want)
		}
	}
	if _, ok := env["GONE"]; ok {
		t.Error("an unset name was kept")
	}

	for _, line := range []string{"=x", "a b=c", "A='open", "A=${B?needed}"} {
		_, err := load(t, loader.Options{}, map[string]string{
			"compose.yaml": "services:\n  app:\n    image: x\n    env_file: app.env\n",
			"app.env":      line,
		})
		if err == nil {
			t.Errorf("%q was accepted", line)
		}
	}
}

func TestIncludeWithOwnProject(t *testing.T) {
	p := mustLoad(t, loader.Options{}, map[string]string{
		"compose.yaml": `
include:
  - path: [sub/base.yaml, sub/more.yaml]
    project_directory: sub
    env_file: sub/values.env
services:
  app: {image: x}
`,
		"sub/base.yaml":  "name: ignored\nservices:\n  db: {image: \"${DB}\"}\n",
		"sub/more.yaml":  "services:\n  db: {user: \"1\"}\n",
		"sub/values.env": "DB=postgres\n",
	})
	if db := p.Services["db"]; db.Image != "postgres" || db.User != "1" || p.Name == "ignored" {
		t.Errorf("db = %q %q, project = %q", db.Image, db.User, p.Name)
	}

	for name, files := range map[string]map[string]string{
		"twice": {"compose.yaml": "include: [a.yaml]\nservices:\n  app: {image: x}\n", "a.yaml": "services:\n  app: {image: y}\n"},
		"loop":  {"compose.yaml": "include: [a.yaml]\n", "a.yaml": "include: [compose.yaml]\n"},
	} {
		if _, err := load(t, loader.Options{}, files); err == nil {
			t.Errorf("%s was accepted", name)
		}
	}
}

package compose_test

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/codifystudios/podkit/client"
	"github.com/codifystudios/podkit/compose"
	"github.com/codifystudios/podkit/compose/loader"
)

// recorder answers like an empty Podman and keeps what gets created.
type recorder struct {
	created map[string][]map[string]any
}

func (r *recorder) ServeHTTP(w http.ResponseWriter, req *http.Request) {
	path := req.URL.Path
	switch {
	case strings.HasSuffix(path, "/containers/json"):
		w.Write([]byte("[]"))
	case strings.HasSuffix(path, "/exists") && strings.Contains(path, "/images/"):
		w.WriteHeader(http.StatusNoContent)
	case strings.HasSuffix(path, "/exists"):
		w.WriteHeader(http.StatusNotFound)
	case strings.Contains(path, "/images/"):
		w.Write([]byte(`{"Id":"abc","Healthcheck":{"Test":["CMD","image-check"],"Retries":9}}`))
	case strings.HasSuffix(path, "/create"):
		kind := strings.Split(strings.TrimSuffix(path, "/create"), "/libpod/")[1]
		body := map[string]any{}
		json.NewDecoder(req.Body).Decode(&body)
		if kind == "secrets" {
			body = map[string]any{"name": req.URL.Query().Get("name")}
		}
		r.created[kind] = append(r.created[kind], body)
		w.WriteHeader(http.StatusCreated)
		w.Write([]byte(`{"Id":"id","ID":"id"}`))
	default:
		w.WriteHeader(http.StatusTeapot)
	}
}

const everything = `
services:
  base: {image: "nginx", network_mode: host}
  app:
    image: example.com/app:1
    command: serve
    user: "1000"
    group_add: [audio]
    tty: true
    stdin_open: true
    restart: on-failure:3
    stop_signal: sigusr1
    stop_grace_period: 1500ms
    healthcheck: {interval: 2s, start_period: 4s}
    platform: linux/arm/v7
    ports: ["127.0.0.1:8000-8001:9000-9001/udp", "70"]
    expose: ["6000-6001/udp", "7000"]
    security_opt: ["no-new-privileges=true", "label:disable", "label=type:x", apparmor=prof, "unmask=/a:/b", seccomp=unconfined]
    devices: ["/dev/fuse"]
    device_cgroup_rules: ["c 1:* rwm", "c 10:10 r"]
    gpus: [{device_ids: ["0"]}]
    logging: {driver: journald, options: {max-size: 2k, path: /l, tag: t}}
    pid: host
    ipc: "service:base"
    uts: host
    userns_mode: "keep-id:uid=5"
    cgroup: private
    volumes_from: ["base:ro", "container:other"]
    privileged: true
    volumes:
      - {type: tmpfs, target: /t, tmpfs: {size: 1m, mode: 01777}}
      - {type: volume, source: data, target: /d, volume: {subpath: sub, nocopy: true}}
      - /host:/h:shared,z
    tmpfs: ["/run:size=1m,noexec"]
    cpus: 1.5
    cpu_shares: 512
    cpuset: "0-1"
    mem_reservation: 32m
    memswap_limit: 128m
    oom_score_adj: -5
    oom_kill_disable: true
    deploy: {resources: {limits: {memory: 64m, pids: 9}}}
    networks:
      net: {aliases: [alias], ipv4_address: 10.5.0.9, mac_address: "02:00:00:00:00:01"}
    dns: 1.1.1.1
    dns_opt: ["ndots:2"]
    runtime: crun
    cgroup_parent: p.slice
networks:
  net: {driver: bridge, internal: true, enable_ipv6: true, driver_opts: {mtu: 1400}, ipam: {driver: host-local, config: [{subnet: 10.5.0.0/24, gateway: 10.5.0.1, ip_range: 10.5.0.64/26}]}}
volumes: {data: {name: fixed, driver: local, driver_opts: {type: tmpfs}}}
`

func TestContainerTranslation(t *testing.T) {
	server := &recorder{created: map[string][]map[string]any{}}
	web := httptest.NewServer(server)
	defer web.Close()
	cli, err := client.New(client.WithHost("tcp://" + web.Listener.Addr().String()))
	if err != nil {
		t.Fatal(err)
	}

	p, err := loader.Load(loader.Options{Dir: write(t, map[string]string{"compose.yaml": everything}), Name: "p", Environment: map[string]string{}})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := compose.New(cli).Up(t.Context(), p, compose.UpOptions{NoStart: true}); err != nil {
		t.Fatal(err)
	}

	var app map[string]any
	for _, c := range server.created["containers"] {
		if c["name"] == "p-app-1" {
			app = c
		}
	}
	for field, want := range map[string]string{
		"command": `["serve"]`, "user": `"1000"`, "groups": `["audio"]`, "terminal": `true`, "stdin": `true`,
		"restart_policy": `"on-failure"`, "restart_tries": `3`, "stop_signal": `10`, "stop_timeout": `2`,
		"healthconfig": `{"Interval":2000000000,"Retries":9,"StartPeriod":4000000000,"Test":["CMD","image-check"],"Timeout":30000000000}`,
		"image_os":     `"linux"`, "image_arch": `"arm"`, "image_variant": `"v7"`,
		"portmappings":      `[{"container_port":9000,"host_ip":"127.0.0.1","host_port":8000,"protocol":"udp"},{"container_port":9001,"host_ip":"127.0.0.1","host_port":8001,"protocol":"udp"},{"container_port":70,"protocol":"tcp"}]`,
		"expose":            `{"6000":"udp","6001":"udp","7000":"tcp"}`,
		"no_new_privileges": `true`, "selinux_opts": `["disable","type:x"]`, "apparmor_profile": `"prof"`,
		"unmask": `["/a","/b"]`, "seccomp_profile_path": `"unconfined"`,
		"devices":            `[{"path":"/dev/fuse"},{"path":"nvidia.com/gpu=0"}]`,
		"device_cgroup_rule": `[{"access":"rwm","allow":true,"major":1,"type":"c"},{"access":"r","allow":true,"major":10,"minor":10,"type":"c"}]`,
		"log_configuration":  `{"driver":"journald","options":{"tag":"t"},"path":"/l","size":2048}`,
		"pidns":              `{"nsmode":"host"}`, "ipcns": `{"nsmode":"container","value":"p-base-1"}`, "utsns": `{"nsmode":"host"}`,
		"userns": `{"nsmode":"keep-id","value":"uid=5"}`, "cgroupns": `{"nsmode":"private"}`,
		"volumes_from": `["p-base-1:ro","other"]`, "privileged": `true`,
		"mounts":          `[{"destination":"/t","options":["size=1048576","mode=1777"],"type":"tmpfs"},{"destination":"/h","options":["z","rbind","shared"],"source":"/host","type":"bind"},{"destination":"/run","options":["size=1m","noexec"],"type":"tmpfs"}]`,
		"volumes":         `[{"dest":"/d","name":"fixed","options":["nocopy"],"subPath":"sub"}]`,
		"resource_limits": `{"cpu":{"cpus":"0-1","period":100000,"quota":150000,"shares":512},"memory":{"disableOOMKiller":true,"limit":67108864,"reservation":33554432,"swap":134217728},"pids":{"limit":9}}`,
		"oom_score_adj":   `-5`,
		"Networks":        `null`,
		"networks":        `{"p_net":{"aliases":["app","alias"],"static_ips":["10.5.0.9"],"static_mac":"02:00:00:00:00:01"}}`,
		"netns":           `{"nsmode":"bridge"}`, "dns_server": `["1.1.1.1"]`, "dns_option": `["ndots:2"]`,
		"oci_runtime": `"crun"`, "cgroup_parent": `"p.slice"`,
	} {
		got, _ := json.Marshal(app[field])
		if string(got) != want {
			t.Errorf("%s = %s, want %s", field, got, want)
		}
	}

	network, _ := json.Marshal(server.created["networks"])
	for _, want := range []string{`"name":"p_net"`, `"internal":true`, `"ipv6_enabled":true`, `"mtu":"1400"`,
		`"ipam_options":{"driver":"host-local"}`, `"start_ip":"10.5.0.64"`, `"end_ip":"10.5.0.127"`} {
		if !strings.Contains(string(network), want) {
			t.Errorf("network lacks %s: %s", want, network)
		}
	}
}

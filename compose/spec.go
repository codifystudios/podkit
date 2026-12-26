package compose

import (
	"errors"
	"fmt"
	"maps"
	"os"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"time"

	"github.com/codifystudios/podkit/api/types/container"
	"github.com/codifystudios/podkit/compose/types"
)

// signals are the numbers of Linux, where the containers run.
var signals = map[string]int{
	"HUP": 1, "INT": 2, "QUIT": 3, "ABRT": 6, "KILL": 9, "USR1": 10, "USR2": 12,
	"PIPE": 13, "ALRM": 14, "TERM": 15, "CONT": 18, "STOP": 19, "TSTP": 20, "WINCH": 28,
}

// spec translates a service into the settings shared by its replicas. The
// names of other objects are resolved through names.
type names struct {
	project  *types.Project
	networks map[string]string
	volumes  map[string]string
	secrets  map[string]string
	configs  map[string]string
}

func (n names) container(service string, number int) string {
	if fixed := n.project.Services[service].ContainerName; fixed != "" {
		return fixed
	}
	return n.project.Name + "-" + service + "-" + strconv.Itoa(number)
}

func optional[T comparable](v T) *T {
	var zero T
	if v == zero {
		return nil
	}
	return &v
}

func (n names) spec(name string, s types.Service) (container.CreateSpec, error) {
	spec := container.CreateSpec{
		Command:          s.Command,
		Entrypoint:       s.Entrypoint,
		WorkDir:          s.WorkingDir,
		CreateWorkingDir: optional(s.WorkingDir != ""),
		User:             s.User,
		Hostname:         s.Hostname,
		Groups:           s.GroupAdd,
		Terminal:         optional(bool(s.TTY)),
		Stdin:            optional(bool(s.StdinOpen)),
		Init:             (*bool)(s.Init),
		Annotations:      s.Annotations,
		Privileged:       optional(bool(s.Privileged)),
		ReadOnlyFS:       optional(bool(s.ReadOnly)),
		CapAdd:           s.CapAdd,
		CapDrop:          s.CapDrop,
		Sysctl:           s.Sysctls,
		ShmSize:          optional(int64(s.ShmSize)),
		DNSServers:       s.DNS,
		DNSSearch:        s.DNSSearch,
		DNSOptions:       s.DNSOptions,
		HostAdd:          s.ExtraHosts,
		CgroupParent:     s.CgroupParent,
		OCIRuntime:       s.Runtime,
		Env:              map[string]string{},
		Labels:           map[string]string{},
	}
	for k, v := range s.Environment {
		if v != nil {
			spec.Env[k] = *v
		}
	}
	maps.Copy(spec.Labels, s.Labels)
	spec.Labels[LabelProject] = n.project.Name
	spec.Labels[LabelService] = name

	if s.OOMScoreAdj != nil {
		score := int(*s.OOMScoreAdj)
		spec.OOMScoreAdj = &score
	}
	if s.StopGracePeriod != nil {
		// Podman counts whole seconds, so round up.
		seconds := uint((time.Duration(*s.StopGracePeriod) + time.Second - 1) / time.Second)
		spec.StopTimeout = &seconds
	}

	var errs []error
	for _, step := range []func(*container.CreateSpec, types.Service) error{
		restartPolicy, stopSignal, expose, security, devices, logging, platform,
		n.network, n.namespaces, n.mounts, n.secretMounts,
	} {
		errs = append(errs, step(&spec, s))
	}
	resources(&spec, s)
	if err := errors.Join(errs...); err != nil {
		return spec, fmt.Errorf("service %s: %w", name, err)
	}
	return spec, nil
}

func restartPolicy(spec *container.CreateSpec, s types.Service) error {
	policy, count, limited := strings.Cut(s.Restart, ":")
	switch policy {
	case "", "no", "always", "unless-stopped", "on-failure":
	default:
		return fmt.Errorf("unknown restart policy %q", s.Restart)
	}
	spec.RestartPolicy = policy
	if limited {
		retries, err := strconv.ParseUint(count, 10, 32)
		if err != nil || policy != "on-failure" {
			return fmt.Errorf("unknown restart policy %q", s.Restart)
		}
		tries := uint(retries)
		spec.RestartRetries = &tries
	}
	return nil
}

func stopSignal(spec *container.CreateSpec, s types.Service) error {
	if s.StopSignal == "" {
		return nil
	}
	number, err := strconv.Atoi(s.StopSignal)
	if err != nil {
		var ok bool
		number, ok = signals[strings.TrimPrefix(strings.ToUpper(s.StopSignal), "SIG")]
		if !ok {
			return fmt.Errorf("unknown stop_signal %q", s.StopSignal)
		}
	}
	spec.StopSignal = &number
	return nil
}

func expose(spec *container.CreateSpec, s types.Service) error {
	for _, p := range s.Ports {
		var host uint64
		if p.Published != "" {
			var err error
			if host, err = strconv.ParseUint(p.Published, 10, 16); err != nil {
				return fmt.Errorf("ports: published %q must be a single port", p.Published)
			}
		}
		spec.PortMappings = append(spec.PortMappings, container.PortMapping{
			HostIP: p.HostIP, HostPort: uint16(host), ContainerPort: uint16(p.Target), Protocol: p.Protocol,
		})
	}
	for _, entry := range s.Expose {
		ports, protocol, _ := strings.Cut(entry, "/")
		from, to, ranged := strings.Cut(ports, "-")
		if !ranged {
			to = from
		}
		first, err1 := strconv.ParseUint(from, 10, 16)
		last, err2 := strconv.ParseUint(to, 10, 16)
		if err1 != nil || err2 != nil || last < first {
			return fmt.Errorf("expose: invalid %q", entry)
		}
		if protocol == "" {
			protocol = "tcp"
		}
		if spec.Expose == nil {
			spec.Expose = map[uint16]string{}
		}
		for port := first; port <= last; port++ {
			spec.Expose[uint16(port)] = protocol
		}
	}
	return nil
}

func security(spec *container.CreateSpec, s types.Service) error {
	for _, option := range s.SecurityOpt {
		// Both key=value and the older key:value are in use.
		key, value := option, ""
		if i := strings.IndexAny(option, "=:"); i >= 0 {
			key, value = option[:i], option[i+1:]
		}
		switch key {
		case "no-new-privileges":
			yes := value == "" || value == "true"
			spec.NoNewPrivileges = &yes
		case "label":
			spec.SelinuxOpts = append(spec.SelinuxOpts, value)
		case "apparmor":
			spec.ApparmorProfile = value
		case "mask":
			spec.Mask = append(spec.Mask, strings.Split(value, ":")...)
		case "unmask":
			spec.Unmask = append(spec.Unmask, strings.Split(value, ":")...)
		case "seccomp":
			if value == "unconfined" {
				spec.SeccompProfilePath = value
				continue
			}
			// The profile is a local file, so its content is sent.
			data, err := os.ReadFile(value)
			if err != nil {
				return fmt.Errorf("security_opt: %w", err)
			}
			spec.SeccompProfile = string(data)
		default:
			return fmt.Errorf("unsupported security_opt %q", option)
		}
	}
	return nil
}

func devices(spec *container.CreateSpec, s types.Service) error {
	for _, path := range s.Devices {
		spec.Devices = append(spec.Devices, container.Device{Path: path})
	}
	for _, gpu := range s.GPUs {
		ids := gpu.DeviceIDs
		if gpu.Count == "all" {
			ids = []string{"all"}
		}
		for _, id := range ids {
			spec.Devices = append(spec.Devices, container.Device{Path: "nvidia.com/gpu=" + id})
		}
	}
	for _, text := range s.DeviceCgroupRules {
		rule, err := deviceRule(text)
		if err != nil {
			return err
		}
		spec.DeviceRules = append(spec.DeviceRules, rule)
	}
	return nil
}

// deviceRule reads rules such as "c 1:3 rwm".
func deviceRule(text string) (container.DeviceRule, error) {
	invalid := fmt.Errorf("device_cgroup_rules: invalid %q", text)
	fields := strings.Fields(text)
	if len(fields) != 3 || !strings.Contains("abc", fields[0]) {
		return container.DeviceRule{}, invalid
	}
	rule := container.DeviceRule{Allow: true, Type: fields[0], Access: fields[2]}
	major, minor, ok := strings.Cut(fields[1], ":")
	if !ok {
		return rule, invalid
	}
	var ok1, ok2 bool
	rule.Major, ok1 = deviceNumber(major)
	rule.Minor, ok2 = deviceNumber(minor)
	if !ok1 || !ok2 {
		return rule, invalid
	}
	return rule, nil
}

// deviceNumber returns nil for *, which stands for all numbers.
func deviceNumber(s string) (*int64, bool) {
	if s == "*" {
		return nil, true
	}
	number, err := strconv.ParseInt(s, 10, 64)
	return &number, err == nil
}

func logging(spec *container.CreateSpec, s types.Service) error {
	if s.Logging == nil {
		return nil
	}
	log := &container.LogSpec{Driver: s.Logging.Driver, Options: map[string]string{}}
	for key, value := range s.Logging.Options {
		switch key {
		case "path":
			log.Path = value
		case "max-size":
			size, err := types.ParseSize(value)
			if err != nil {
				return fmt.Errorf("logging: %w", err)
			}
			log.Size = size
		default:
			log.Options[key] = value
		}
	}
	spec.Log = log
	return nil
}

func platform(spec *container.CreateSpec, s types.Service) error {
	if s.Platform == "" {
		return nil
	}
	parts := strings.Split(s.Platform, "/")
	if len(parts) < 2 || len(parts) > 3 {
		return fmt.Errorf("invalid platform %q", s.Platform)
	}
	spec.ImageOS, spec.ImageArch = parts[0], parts[1]
	if len(parts) == 3 {
		spec.ImageVariant = parts[2]
	}
	return nil
}

func (n names) network(spec *container.CreateSpec, s types.Service) error {
	mode := s.NetworkMode
	switch {
	case mode == "":
		spec.NetNS = &container.Namespace{Mode: "bridge"}
	case mode == "host", mode == "none", mode == "bridge", mode == "slirp4netns", mode == "pasta":
		spec.NetNS = &container.Namespace{Mode: mode}
		return nil
	case strings.HasPrefix(mode, "service:"), strings.HasPrefix(mode, "container:"):
		spec.NetNS = n.shared(mode)
		return nil
	default:
		return fmt.Errorf("unsupported network_mode %q", mode)
	}

	joined := s.Networks
	if len(joined) == 0 {
		joined = map[string]*types.ServiceNetwork{"default": nil}
	}
	if s.MACAddress != "" && len(joined) > 1 {
		return errors.New("mac_address needs a single network; set it per network")
	}
	spec.Networks = map[string]container.NetworkOptions{}
	for key, settings := range joined {
		service := spec.Labels[LabelService]
		options := container.NetworkOptions{Aliases: []string{service}, StaticMAC: s.MACAddress}
		if settings != nil {
			options.Aliases = append(options.Aliases, settings.Aliases...)
			for _, ip := range []string{settings.IPv4Address, settings.IPv6Address} {
				if ip != "" {
					options.StaticIPs = append(options.StaticIPs, ip)
				}
			}
			if settings.MACAddress != "" {
				options.StaticMAC = settings.MACAddress
			}
		}
		spec.Networks[n.networks[key]] = options
	}
	return nil
}

// shared joins the namespace of another service or container.
func (n names) shared(mode string) *container.Namespace {
	kind, name, _ := strings.Cut(mode, ":")
	if kind == "service" {
		name = n.container(name, 1)
	}
	return &container.Namespace{Mode: "container", Value: name}
}

func (n names) namespaces(spec *container.CreateSpec, s types.Service) error {
	for _, ns := range []struct {
		mode   string
		target **container.Namespace
	}{{s.PID, &spec.PidNS}, {s.IPC, &spec.IpcNS}, {s.UTS, &spec.UtsNS}, {s.UsernsMode, &spec.UserNS}, {s.Cgroup, &spec.CgroupNS}} {
		switch kind, value, _ := strings.Cut(ns.mode, ":"); kind {
		case "":
		case "service", "container":
			*ns.target = n.shared(ns.mode)
		default:
			*ns.target = &container.Namespace{Mode: kind, Value: value}
		}
	}
	// Both settings need a namespace of their own, whatever the host defaults to.
	if s.Hostname != "" && spec.UtsNS == nil {
		spec.UtsNS = &container.Namespace{Mode: "private"}
	}
	if s.ShmSize != 0 && spec.IpcNS == nil {
		spec.IpcNS = &container.Namespace{Mode: "private"}
	}
	for _, from := range s.VolumesFrom {
		parts := strings.Split(from, ":")
		var name string
		if parts[0] == "container" && len(parts) > 1 {
			name, parts = parts[1], parts[1:]
		} else {
			name = n.container(parts[0], 1)
		}
		if len(parts) > 1 {
			name += ":" + parts[1]
		}
		spec.VolumesFrom = append(spec.VolumesFrom, name)
	}
	return nil
}

func (n names) mounts(spec *container.CreateSpec, s types.Service) error {
	for _, m := range s.Volumes {
		var options []string
		if m.ReadOnly {
			options = append(options, "ro")
		}
		if m.Bind.SELinux != "" {
			options = append(options, m.Bind.SELinux)
		}

		switch m.Type {
		case types.MountBind:
			options = append(options, "rbind")
			if m.Bind.Propagation != "" {
				options = append(options, m.Bind.Propagation)
			}
			spec.Mounts = append(spec.Mounts, container.MountSpec{
				Type: "bind", Source: m.Source, Destination: m.Target, Options: options,
			})
		case types.MountVolume:
			if m.Volume.NoCopy {
				options = append(options, "nocopy")
			}
			spec.Volumes = append(spec.Volumes, container.NamedVolume{
				Name: n.volumes[m.Source], Dest: m.Target, Options: options, SubPath: m.Volume.Subpath,
			})
		case types.MountTmpfs:
			if m.Tmpfs.Size > 0 {
				options = append(options, "size="+strconv.FormatInt(int64(m.Tmpfs.Size), 10))
			}
			if m.Tmpfs.Mode > 0 {
				options = append(options, "mode="+strconv.FormatUint(uint64(m.Tmpfs.Mode), 8))
			}
			spec.Mounts = append(spec.Mounts, container.MountSpec{Type: "tmpfs", Destination: m.Target, Options: options})
		}
	}
	for _, entry := range s.Tmpfs {
		target, list, _ := strings.Cut(entry, ":")
		mount := container.MountSpec{Type: "tmpfs", Destination: target}
		if list != "" {
			mount.Options = strings.Split(list, ",")
		}
		spec.Mounts = append(spec.Mounts, mount)
	}
	return nil
}

// secretMounts puts secrets below /run/secrets and configs in the root.
func (n names) secretMounts(spec *container.CreateSpec, s types.Service) error {
	for _, list := range []struct {
		refs   []types.SecretRef
		names  map[string]string
		prefix string
	}{{s.Secrets, n.secrets, ""}, {s.Configs, n.configs, "/"}} {
		for _, ref := range list.refs {
			target := ref.Target
			if target == "" {
				target = list.prefix + ref.Source
			}
			spec.Secrets = append(spec.Secrets, container.Secret{
				Source: list.names[ref.Source], Target: filepath.ToSlash(target),
				UID: uint32(ref.UID), GID: uint32(ref.GID), Mode: uint32(ref.Mode),
			})
		}
	}
	return nil
}

func resources(spec *container.CreateSpec, s types.Service) {
	var limits types.Limits
	var reserved types.Reservation
	if s.Deploy != nil {
		limits, reserved = s.Deploy.Resources.Limits, s.Deploy.Resources.Reservations
	}
	first := func(a, b int64) int64 {
		if a != 0 {
			return a
		}
		return b
	}

	cpu := container.CPUResources{Cpus: s.CPUSet}
	cpu.Shares = optional(uint64(s.CPUShares))
	cpu.Quota = optional(int64(s.CPUQuota))
	cpu.Period = optional(uint64(s.CPUPeriod))
	cpus := float64(s.CPUs)
	if cpus == 0 {
		cpus = float64(limits.CPUs)
	}
	if cpus > 0 {
		period := uint64(100_000)
		quota := int64(cpus * float64(period))
		cpu.Period, cpu.Quota = &period, &quota
	}

	memory := container.MemoryResources{
		Limit:       optional(first(int64(s.MemLimit), int64(limits.Memory))),
		Reservation: optional(first(int64(s.MemReservation), int64(reserved.Memory))),
		Swap:        optional(int64(s.MemSwapLimit)),
	}
	memory.DisableOOMKiller = optional(bool(s.OOMKillDisable))

	out := container.ResourceLimits{}
	if cpu != (container.CPUResources{}) {
		out.CPU = &cpu
	}
	if memory != (container.MemoryResources{}) {
		out.Memory = &memory
	}
	if pids := first(int64(s.PidsLimit), int64(limits.Pids)); pids != 0 {
		out.Pids = &container.PidsResources{Limit: pids}
	}
	if out.CPU != nil || out.Memory != nil || out.Pids != nil {
		spec.ResourceLimits = &out
	}

	for _, name := range slices.Sorted(maps.Keys(s.Ulimits)) {
		limit := s.Ulimits[name]
		spec.Rlimits = append(spec.Rlimits, container.Rlimit{
			Type: name, Soft: uint64(limit.Soft), Hard: uint64(limit.Hard),
		})
	}
}

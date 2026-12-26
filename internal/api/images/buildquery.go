package images

import (
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"maps"
	"net/url"
	"slices"
	"strconv"

	"github.com/codifystudios/podkit/api/types/image"
	"github.com/codifystudios/podkit/internal/query"
)

// jsonValue sends v as JSON unless it is an empty list.
func jsonValue[T any](q url.Values, key string, v []T) error {
	if len(v) == 0 {
		return nil
	}
	data, err := json.Marshal(v)
	if err != nil {
		return fmt.Errorf("encode %s: %w", key, err)
	}
	q.Set(key, string(data))
	return nil
}

func settingsQuery(q url.Values, s image.BuildSettings) error {
	for _, platform := range s.Platforms {
		q.Add("platform", platform)
	}

	for key, value := range map[string][]string{
		"setenv": s.Env, "unsetenv": s.UnsetEnv, "unsetlabel": s.UnsetLabels,
		"unsetannotation": s.UnsetAnnotations, "layerLabel": s.LayerLabels,
		"osfeature": s.OSFeatures, "volume": s.Volumes,
		"transientRunMounts": s.TransientRunMounts, "groupadd": s.GroupAdd,
	} {
		query.SetStrings(q, key, value)
	}

	for key, value := range map[string][]string{
		"annotations": s.Annotations, "cppflags": s.CPPFlags, "excludes": s.Excludes,
		"labelopts": s.LabelOpts, "extrahosts": s.ExtraHosts, "dnsservers": s.DNSServers,
		"dnssearch": s.DNSSearch, "dnsoptions": s.DNSOptions, "addcaps": s.AddCapabilities,
		"dropcaps": s.DropCapabilities, "devices": s.Devices, "secrets": s.Secrets,
		"ulimits": s.Ulimits, "cachefrom": s.CacheFrom, "cacheto": s.CacheTo,
	} {
		if err := jsonValue(q, key, value); err != nil {
			return err
		}
	}
	if err := jsonValue(q, "nsoptions", s.Namespaces); err != nil {
		return err
	}
	if s.IDMappings != nil {
		data, err := json.Marshal(s.IDMappings)
		if err != nil {
			return fmt.Errorf("encode ID mappings: %w", err)
		}
		q.Set("idmappingoptions", string(data))
	}

	for key, value := range map[string]string{
		"manifest": s.Manifest, "from": s.From, "ignorefile": s.IgnoreFile,
		"networkmode": s.NetworkMode, "seccomp": s.SeccompProfile,
		"apparmor": s.AppArmorProfile, "isolation": s.Isolation, "cpusetcpus": s.CPUSetCPUs,
		"cpusetmems": s.CPUSetMems, "cgroupparent": s.CgroupParent,
		"compressionFormat": string(s.CompressionFormat), "osversion": s.OSVersion,
		"sourcePolicy": s.SourcePolicy, "registry": s.Registry,
		"rusagelogfile": s.RusageLogFile,
	} {
		query.SetString(q, key, value)
	}

	for key, value := range map[string]*bool{
		"identitylabel": s.IdentityLabel, "forceCompressionFormat": s.ForceCompressionFormat,
		"skipunusedstages": s.SkipUnusedStages, "inheritlabels": s.InheritLabels,
		"inheritannotations": s.InheritAnnotations, "createdannotation": s.CreatedAnnotation,
		"compatvolumes": s.CompatVolumes,
	} {
		query.SetOptionalBool(q, key, value)
	}

	for key, on := range map[string]bool{
		"allplatforms": s.AllPlatforms, "nohosts": s.NoHosts, "httpproxy": s.HTTPProxy,
		"squash": s.Squash, "omithistory": s.OmitHistory, "save-stages": s.SaveStages,
		"stage-labels": s.StageLabels, "ignore": s.IgnoreUnknownInstructions,
		"rewritetimestamp": s.RewriteTimestamp, "rusage": s.LogRusage,
	} {
		query.SetFlag(q, key, on)
	}

	for key, value := range map[string]int64{
		"cpuperiod": int64(s.CPUPeriod), "cpuquota": s.CPUQuota, "cpushares": int64(s.CPUShares),
		"memory": s.Memory, "memswap": s.MemorySwap, "shmsize": s.ShmSize,
	} {
		if value != 0 {
			q.Set(key, strconv.FormatInt(value, 10))
		}
	}

	query.SetOptionalInt(q, "jobs", s.Jobs)
	query.SetOptionalInt(q, "compressionLevel", s.CompressionLevel)
	query.SetOptionalInt(q, "retry", s.Retry)
	if s.RetryDelay > 0 {
		q.Set("retry-delay", s.RetryDelay.String())
	}
	if s.CacheTTL > 0 {
		q.Set("cachettl", s.CacheTTL.String())
	}
	if s.SourceDateEpoch != nil {
		q.Set("sourcedateepoch", strconv.FormatInt(s.SourceDateEpoch.Unix(), 10))
	}
	if s.Timestamp != nil {
		q.Set("timestamp", strconv.FormatInt(s.Timestamp.Unix(), 10))
	}

	if sbom := s.SBOM; sbom != nil {
		query.SetString(q, "sbom-scanner-image", sbom.ScannerImage)
		query.SetString(q, "sbom-merge-strategy", sbom.MergeStrategy)
		query.SetString(q, "sbom-output", sbom.Output)
		query.SetString(q, "sbom-purl-output", sbom.PURLOutput)
		query.SetString(q, "sbom-image-output", sbom.ImageOutput)
		query.SetString(q, "sbom-image-purl-output", sbom.ImagePURLOutput)
		return jsonValue(q, "sbom-scanner-command", sbom.Commands)
	}
	return nil
}

// contextQuery adds the named contexts and returns those to upload.
func contextQuery(q url.Values, contexts map[string]image.BuildContext, local bool) (map[string]io.Reader, error) {
	uploads := map[string]io.Reader{}
	for _, name := range slices.Sorted(maps.Keys(contexts)) {
		c := contexts[name]
		set := 0
		for _, ok := range []bool{c.Image != "", c.URL != "", c.Path != "", c.Archive != nil} {
			if ok {
				set++
			}
		}
		if name == "" || set != 1 {
			return nil, fmt.Errorf("build context %q needs exactly one source", name)
		}
		switch {
		case c.Image != "":
			q.Add("additionalbuildcontexts", name+"=image:"+c.Image)
		case c.URL != "":
			q.Add("additionalbuildcontexts", name+"=url:"+c.URL)
		case c.Path != "":
			if !local {
				return nil, errors.New("path contexts need BuildLocal; upload an Archive instead")
			}
			q.Add("additionalbuildcontexts", name+"=localpath:"+c.Path)
		default:
			if local {
				return nil, errors.New("BuildLocal cannot upload contexts")
			}
			uploads[name] = c.Archive
		}
	}
	return uploads, nil
}

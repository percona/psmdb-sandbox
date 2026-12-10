package main

import (
	"encoding/json"
	"os"
	"path/filepath"
	"regexp"
	"strings"
)

// Ansible's pmm_image default in pmm_server_install.yml.
const defaultCloudPmmImage = "docker.io/percona/pmm-server:latest"

var pmmManagedVersionRe = regexp.MustCompile(`(?m)^\s*(?:PMMVersion|Version):\s*(\S+)`)

type dockerContainerInspect struct {
	Name   string `json:"Name"`
	Config struct {
		Env []string `json:"Env"`
	} `json:"Config"`
}

func cloudPmmImage(cfg Config) string {
	return strDefault(strings.TrimSpace(cfg.PmmImage), defaultCloudPmmImage)
}

func pmmVersionFile(envID string) string {
	return filepath.Join(versionsDir, envID+"-pmm-version")
}

// imageVersion shows the version recorded at deploy time, since tags such as latest move.
func imageVersion(versions map[string]string, image string) string {
	if v := versions[image]; v != "" {
		return v
	}
	if image == "" {
		return "—"
	}
	if idx := strings.LastIndex(image, ":"); idx >= 0 && idx < len(image)-1 {
		return image[idx+1:]
	}
	return image
}

// pmmManagedVersion prefers PMMVersion because Version is the component build version.
func pmmManagedVersion(out string) string {
	var version string
	for _, m := range pmmManagedVersionRe.FindAllStringSubmatch(out, -1) {
		if strings.HasPrefix(strings.TrimSpace(m[0]), "PMMVersion") {
			return m[1]
		}
		if version == "" {
			version = m[1]
		}
	}
	return version
}

func resolveImageVersions(envID, platform string, cfg Config) map[string]string {
	if platform == "docker" {
		return dockerImageVersions(envID, cfg)
	}
	if !boolDefault(cfg.EnablePmm, false) {
		return nil
	}
	data, err := os.ReadFile(pmmVersionFile(envID))
	if err != nil {
		return nil
	}
	if v := pmmManagedVersion(string(data)); v != "" {
		return map[string]string{cloudPmmImage(cfg): v}
	}
	return nil
}

func dockerImageVersions(envID string, cfg Config) map[string]string {
	prefix := strDefault(cfg.Prefix, envID)
	names, err := dockerEnvironmentContainerNames(prefix)
	if err != nil || len(names) == 0 {
		return nil
	}
	out, err := execOutput("docker", append([]string{"inspect"}, names...)...)
	if err != nil {
		return nil
	}
	var containers []dockerContainerInspect
	if err := json.Unmarshal([]byte(out), &containers); err != nil {
		return nil
	}
	versions := containerImageVersions(prefix, cfg, containers)
	for _, ns := range sortedPmmServers(cfg.PmmServers) {
		if ns.Config.PmmServerImage == "" {
			continue
		}
		// pmm-managed prints its version on stderr.
		out, err := execCommand("docker", "exec", prefix+"-"+ns.Name, "pmm-managed", "--version").CombinedOutput()
		if v := pmmManagedVersion(string(out)); err == nil && v != "" {
			versions[ns.Config.PmmServerImage] = v
		}
	}
	return versions
}

// containerImageVersions reads versions from the environment that each Percona image bakes in.
func containerImageVersions(prefix string, cfg Config, containers []dockerContainerInspect) map[string]string {
	type images struct{ psmdb, pbm string }
	topologies := map[string]images{}
	for name, c := range cfg.Clusters {
		topologies[name] = images{c.PsmdbImage, c.PbmImage}
	}
	for name, r := range cfg.Replsets {
		topologies[name] = images{r.PsmdbImage, r.PbmImage}
	}
	versions := map[string]string{}
	for _, c := range containers {
		name := strings.TrimPrefix(c.Name, "/")
		owner := ""
		for topo := range topologies {
			if strings.HasPrefix(name, prefix+"-"+topo+"-") && len(topo) > len(owner) {
				owner = topo
			}
		}
		if owner == "" {
			continue
		}
		env := map[string]string{}
		for _, kv := range c.Config.Env {
			if k, v, ok := strings.Cut(kv, "="); ok {
				env[k] = v
			}
		}
		img := topologies[owner]
		if v := env["PSMDB_VERSION"]; v != "" && img.psmdb != "" {
			versions[img.psmdb] = v
		} else if v := env["PBM_VERSION"]; v != "" && img.pbm != "" {
			versions[img.pbm] = v
		}
	}
	return versions
}

package main

import (
	"html/template"
	"os"
	"reflect"
	"strings"
	"testing"
)

func inspected(name string, env ...string) dockerContainerInspect {
	var c dockerContainerInspect
	c.Name = "/" + name
	c.Config.Env = env
	return c
}

func TestContainerImageVersions(t *testing.T) {
	cfg := Config{
		Replsets: map[string]ReplsetConfig{
			"rs0":  {PsmdbImage: "percona/percona-server-mongodb:latest", PbmImage: "percona/percona-backup-mongodb:latest"},
			"rs01": {PsmdbImage: "percona/percona-server-mongodb:8.0"},
		},
		Clusters: map[string]ClusterConfig{
			"cl01": {PsmdbImage: "percona/percona-server-mongodb:7.0"},
		},
	}
	got := containerImageVersions("env", cfg, []dockerContainerInspect{
		inspected("env-rs0-svr0", "PSMDB_VERSION=8.2.1-1"),
		inspected("env-rs0-pbm-cli", "PBM_VERSION=2.17.1-1"),
		inspected("env-rs0-svr0-pbm-agent"),
		inspected("env-rs0-svr0-pmm-client"),
		inspected("env-rs01-svr0", "PSMDB_VERSION=8.0.32-14"),
		inspected("env-cl01-mongos00", "PSMDB_VERSION=7.0.48-25"),
		inspected("env-other-svr0", "PSMDB_VERSION=6.0.1-1"),
	})
	want := map[string]string{
		"percona/percona-server-mongodb:latest": "8.2.1-1",
		"percona/percona-backup-mongodb:latest": "2.17.1-1",
		"percona/percona-server-mongodb:8.0":    "8.0.32-14",
		"percona/percona-server-mongodb:7.0":    "7.0.48-25",
	}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("got %v, want %v", got, want)
	}
}

func TestPmmManagedVersion(t *testing.T) {
	for _, tc := range []struct{ out, want string }{
		{"ProjectName: pmm-managed\nVersion: 3.11.0-dev\nPMMVersion: 3.11.0\n", "3.11.0"},
		{"ProjectName: pmm-managed\nVersion: 2.44.1\n", "2.44.1"},
		{"Error: No such container: pmm-server\n", ""},
	} {
		if got := pmmManagedVersion(tc.out); got != tc.want {
			t.Errorf("pmmManagedVersion(%q) = %q, want %q", tc.out, got, tc.want)
		}
	}
}

func TestResolveCloudPmmVersion(t *testing.T) {
	old := versionsDir
	versionsDir = t.TempDir()
	t.Cleanup(func() { versionsDir = old })
	if err := os.WriteFile(pmmVersionFile("e1"), []byte("\nProjectName: pmm-managed\nPMMVersion: 3.11.0\n"), 0644); err != nil {
		t.Fatal(err)
	}
	enabled, disabled := true, false

	got := resolveImageVersions("e1", "aws", Config{EnablePmm: &enabled})
	if want := map[string]string{defaultCloudPmmImage: "3.11.0"}; !reflect.DeepEqual(got, want) {
		t.Fatalf("default image: got %v, want %v", got, want)
	}
	got = resolveImageVersions("e1", "chaos", Config{EnablePmm: &enabled, PmmImage: "perconalab/pmm-server:dev-latest"})
	if want := map[string]string{"perconalab/pmm-server:dev-latest": "3.11.0"}; !reflect.DeepEqual(got, want) {
		t.Fatalf("custom image: got %v, want %v", got, want)
	}
	if got := resolveImageVersions("e1", "aws", Config{EnablePmm: &disabled}); got != nil {
		t.Fatalf("PMM disabled: got %v", got)
	}
	if got := resolveImageVersions("missing", "aws", Config{EnablePmm: &enabled}); got != nil {
		t.Fatalf("no version file: got %v", got)
	}
}

func TestIndexShowsRecordedImageVersions(t *testing.T) {
	tmpl, err := template.New("").Funcs(funcMap).ParseFS(uiAssets, "templates/layout.html", "templates/index.html")
	if err != nil {
		t.Fatal(err)
	}
	enabled := true
	dockerCfg := Config{
		Replsets: map[string]ReplsetConfig{"rs0": {
			PsmdbImage: "percona/percona-server-mongodb:latest",
			PbmImage:   "percona/percona-backup-mongodb:latest",
			EnablePbm:  &enabled,
		}},
		PmmServers: map[string]PmmServerConfig{"pmm": {PmmServerImage: "percona/pmm-server:latest"}},
	}
	data := IndexData{Environments: []EnvEntry{
		{"resolved", &Environment{Platform: "docker", Status: "running", Config: dockerCfg, ImageVersions: map[string]string{
			"percona/percona-server-mongodb:latest": "8.0.32-14",
			"percona/percona-backup-mongodb:latest": "2.17.1-1",
			"percona/pmm-server:latest":             "3.11.0",
		}}},
		{"pending", &Environment{Platform: "docker", Status: "configured", Config: dockerCfg}},
		{"cloud", &Environment{Platform: "aws", Status: "running", Config: Config{EnablePmm: &enabled}, ImageVersions: map[string]string{
			defaultCloudPmmImage: "3.10.0",
		}}},
	}}
	var out strings.Builder
	if err := tmpl.ExecuteTemplate(&out, "layout", data); err != nil {
		t.Fatal(err)
	}
	rows := strings.Split(out.String(), `class="env-row`)[1:]
	if len(rows) != 3 {
		t.Fatalf("expected 3 rows, got %d", len(rows))
	}
	for i, want := range [][]string{
		{"PSMDB 8.0.32-14", "PBM 2.17.1-1", "PMM 3.11.0"},
		{"PSMDB latest", "PBM latest", "PMM latest"},
		{"PMM 3.10.0"},
	} {
		for _, s := range want {
			if !strings.Contains(rows[i], s) {
				t.Errorf("row %d missing %q", i, s)
			}
		}
	}
}

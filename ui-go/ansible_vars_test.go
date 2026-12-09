package main

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"strings"
	"testing"
)

func TestValidateAnsibleVars(t *testing.T) {
	valid := map[string]string{
		"mongo_admin_user":     "root",
		"mongo_admin_password": "Pa55_w.o~r-d",
		"pbmpwd":               strings.Repeat("a", 64),
		"pbm_backup_schedule":  "0 1 * * *",
		"audit_filter":         `{ atype: "authCheck" }`,
		"_private":             "x",
	}
	if err := validateAnsibleVars(Config{AnsibleVars: valid}); err != nil {
		t.Fatalf("valid variables rejected: %v", err)
	}
	for _, key := range []string{"", "1abc", "a-b", "a b", "a.b", "{{x}}", strings.Repeat("a", 65)} {
		if err := validateAnsibleVars(Config{AnsibleVars: map[string]string{key: "x"}}); err == nil {
			t.Errorf("variable name %q accepted", key)
		}
	}
	for key := range credentialAnsibleVars {
		for _, value := range []string{"", "percona';touch${IFS}x;#", "a b", "$(id)", "`id`", `a"b`, "p@ss", "p%41", "{{ lookup('pipe','id') }}", "a\nb", strings.Repeat("a", 65)} {
			if err := validateAnsibleVars(Config{AnsibleVars: map[string]string{key: value}}); err == nil {
				t.Errorf("%s = %q accepted", key, value)
			}
		}
	}
}

func TestCredentialInputsMatchServerRule(t *testing.T) {
	content, err := os.ReadFile(filepath.Join("templates", "configure.html"))
	if err != nil {
		t.Fatal(err)
	}
	pattern := strings.TrimSuffix(strings.TrimPrefix(credentialRe.String(), "^"), "$")
	for _, key := range []string{"mongo_admin_user", "mongo_admin_password", "pbm_agent_user", "pbmpwd"} {
		input := regexp.MustCompile(`<input[^>]*name="cred_` + key + `"[^>]*>`).FindString(string(content))
		if !strings.Contains(input, `pattern="`+pattern+`"`) || !strings.Contains(input, `maxlength="64"`) {
			t.Errorf("%s input does not match credentialRe %q: %s", key, pattern, input)
		}
	}
}

func TestTopologyAnsibleVarsMarksUIValuesUnsafe(t *testing.T) {
	cfg := Config{AnsibleVars: map[string]string{"mongo_admin_password": "{{ lookup('pipe','id') }}"}}
	encoded, err := json.Marshal(topologyAnsibleVars(cfg, "aws", "rs01", map[string]string{"ca_staging_dir": "/tmp/x"}))
	if err != nil {
		t.Fatal(err)
	}
	got := string(encoded)
	if !strings.Contains(got, `"mongo_admin_password":{"__ansible_unsafe":"{{ lookup('pipe','id') }}"}`) {
		t.Fatalf("UI value not marked unsafe: %s", got)
	}
	if !strings.Contains(got, `"ca_staging_dir":"/tmp/x"`) || !strings.Contains(got, `"use_tls":false`) {
		t.Fatalf("internal variables changed: %s", got)
	}
}

func TestAnsibleDoesNotTemplateUIValues(t *testing.T) {
	if _, err := exec.LookPath("ansible-playbook"); err != nil {
		t.Skip("ansible-playbook not installed")
	}
	dir := t.TempDir()
	marker := filepath.Join(dir, "marker")
	playbook := filepath.Join(dir, "play.yml")
	if err := os.WriteFile(playbook, []byte(`- hosts: localhost
  connection: local
  gather_facts: false
  tasks:
    - ansible.builtin.copy:
        content: "{{ probe }}"
        dest: "`+filepath.Join(dir, "out")+`"
`), 0o600); err != nil {
		t.Fatal(err)
	}
	payload := "{{ lookup('pipe', 'touch " + marker + "') }}"
	encoded, _ := json.Marshal(topologyAnsibleVars(Config{AnsibleVars: map[string]string{"probe": payload}}, "aws", "rs01", nil))
	cmd := exec.Command("ansible-playbook", "-i", "localhost,", playbook, "--extra-vars", string(encoded))
	cmd.Env = append(os.Environ(), "ANSIBLE_LOCAL_TEMP="+filepath.Join(dir, "tmp"))
	if out, err := cmd.CombinedOutput(); err != nil {
		t.Fatalf("ansible-playbook: %v\n%s", err, out)
	}
	if _, err := os.Stat(marker); err == nil {
		t.Fatal("Ansible rendered a value from the UI as a template")
	}
	if out, _ := os.ReadFile(filepath.Join(dir, "out")); string(out) != payload {
		t.Fatalf("value changed: %q", out)
	}
}

func TestSaveEnvironmentHandlerRejectsUnsafeCredential(t *testing.T) {
	dir := t.TempDir()
	origStateFile := stateFile
	stateFile = dir + "/environments.json"
	t.Cleanup(func() { stateFile = origStateFile })

	body := `{"env_id":"poc","platform":"aws","config":{"ansible_vars":{"mongo_admin_password":"percona';touch${IFS}x;#"}}}`
	rec := httptest.NewRecorder()
	saveEnvironmentHandler(rec, httptest.NewRequest(http.MethodPost, "/api/environment", strings.NewReader(body)))
	if rec.Code != http.StatusBadRequest || !strings.Contains(rec.Body.String(), "invalid value for mongo_admin_password") {
		t.Fatalf("expected 400 for unsafe credential, got %d: %s", rec.Code, rec.Body.String())
	}
	if _, err := os.Stat(stateFile); err == nil {
		t.Fatal("environment with unsafe credential was saved")
	}
}

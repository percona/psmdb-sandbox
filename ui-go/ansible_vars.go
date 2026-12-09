package main

import (
	"fmt"
	"regexp"
)

var ansibleVarNameRe = regexp.MustCompile(`^[A-Za-z_][A-Za-z0-9_]{0,63}$`)

// credentialRe allows only characters that need no escaping in shell commands, JavaScript strings or URIs.
var credentialRe = regexp.MustCompile(`^[A-Za-z0-9_.~\-]{1,64}$`)

var credentialAnsibleVars = map[string]bool{
	"mongo_admin_user":        true,
	"mongo_admin_password":    true,
	"pbmuser":                 true,
	"pbm_agent_user":          true,
	"pbmpwd":                  true,
	"mongodb_pmm_user":        true,
	"mongodb_pmm_user_pwd":    true,
	"pmm_server_user":         true,
	"pmm_server_pwd":          true,
	"mongodb_mongot_user":     true,
	"mongodb_mongot_password": true,
}

func validateAnsibleVars(cfg Config) error {
	for key, value := range cfg.AnsibleVars {
		if !ansibleVarNameRe.MatchString(key) {
			return fmt.Errorf("invalid Ansible variable name %q: use letters, digits and underscores, not starting with a digit (max 64 chars)", key)
		}
		if credentialAnsibleVars[key] && !credentialRe.MatchString(value) {
			return fmt.Errorf("invalid value for %s: use 1-64 letters, digits, or the characters _ . ~ -", key)
		}
	}
	return nil
}

// ansibleUnsafe marks a value so Ansible never renders it as a Jinja template.
func ansibleUnsafe(value string) map[string]string {
	return map[string]string{"__ansible_unsafe": value}
}

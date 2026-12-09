package main

import (
	"fmt"
	"strings"
)

// sshConfigInjectShell appends each inventory's generated SSH config to ~/.ssh/config.
func sshConfigInjectShell(filePrefix, envID string, names []string) string {
	var b strings.Builder
	b.WriteString(`{ _sshcfg="${HOME}/.ssh/config"; `)
	b.WriteString(`mkdir -p "${HOME}/.ssh" && chmod 700 "${HOME}/.ssh"; `)
	b.WriteString(`[ -f "${_sshcfg}" ] || touch "${_sshcfg}"; `)
	b.WriteString(`chmod 600 "${_sshcfg}"; `)
	for _, name := range names {
		src := shellQuote(filePrefix + "_ssh_config_" + name)
		begin := shellQuote("# BEGIN psmdb-sandbox:" + envID + ":" + name)
		end := shellQuote("# END psmdb-sandbox:" + envID + ":" + name)
		b.WriteString(fmt.Sprintf(
			`if [ -f %[1]s ]; then `+
				`awk -v b=%[2]s -v e=%[3]s '$0==b{skip=1;next} skip&&$0==e{skip=0;next} !skip' "${_sshcfg}" > "${_sshcfg}.psmdb-sandbox_tmp" && mv "${_sshcfg}.psmdb-sandbox_tmp" "${_sshcfg}"; `+
				`printf '\n%%s\n' %[2]s >> "${_sshcfg}"; `+
				`cat %[1]s >> "${_sshcfg}"; `+
				`printf '%%s\n' %[3]s >> "${_sshcfg}"; `+
				`printf '==> Added SSH config block for %%s to %%s\n' %[4]s "${_sshcfg}"; `+
				`fi; `,
			src, begin, end, shellQuote(name),
		))
	}
	b.WriteString("}")
	return b.String()
}

// sshConfigRemoveShell removes each inventory's block from ~/.ssh/config.
func sshConfigRemoveShell(envID string, names []string) string {
	var b strings.Builder
	b.WriteString(`{ _sshcfg="${HOME}/.ssh/config"; `)
	b.WriteString(`if [ -f "${_sshcfg}" ]; then `)
	for _, name := range names {
		begin := shellQuote("# BEGIN psmdb-sandbox:" + envID + ":" + name)
		end := shellQuote("# END psmdb-sandbox:" + envID + ":" + name)
		b.WriteString(fmt.Sprintf(
			`awk -v b=%[1]s -v e=%[2]s '$0==b{skip=1;next} skip&&$0==e{skip=0;next} !skip' "${_sshcfg}" > "${_sshcfg}.psmdb-sandbox_tmp" && mv "${_sshcfg}.psmdb-sandbox_tmp" "${_sshcfg}"; `+
				`printf '==> Removed SSH config block for %%s from %%s\n' %[3]s "${_sshcfg}"; `,
			begin, end, shellQuote(name),
		))
	}
	b.WriteString("fi; }")
	return b.String()
}

// replaceSSHBlock replaces (or inserts/removes) a marked block in sshConfig.
// If newBlock is empty the entire block is removed.
func replaceSSHBlock(sshConfig, beginMarker, endMarker, newBlock string) string {
	lines := strings.Split(sshConfig, "\n")
	var out []string
	inside := false
	found := false
	for _, line := range lines {
		if strings.TrimSpace(line) == beginMarker {
			inside = true
			found = true
			if newBlock != "" {
				out = append(out, strings.TrimRight(newBlock, "\n"))
			}
			continue
		}
		if inside {
			if strings.TrimSpace(line) == endMarker {
				inside = false
			}
			continue
		}
		out = append(out, line)
	}
	if !found && newBlock != "" {
		// Append the new block.
		if len(out) > 0 && out[len(out)-1] != "" {
			out = append(out, "")
		}
		out = append(out, strings.TrimRight(newBlock, "\n"))
	}
	result := strings.Join(out, "\n")
	// Ensure file ends with a newline.
	if !strings.HasSuffix(result, "\n") {
		result += "\n"
	}
	return result
}

package engine

import (
	"fmt"
	"log/slog"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"sync"
	"time"

	"ozevpn/internal/procutil"
)

// Windows Firewall rules for the extracted sing-box.
//
// sing-tun adds its own inbound "sing-tun (<path>)" Allow rule, which TUN mode needs (TCP is
// terminated by a listener on the TUN address, and ozevpn0 is a Public network). But the first
// time sing-box listens Windows asks the user; "Cancel" (or a closed prompt) leaves inbound
// Block rules for that path, and Block overrides Allow: TCP through the tunnel then dies while
// DNS (UDP) keeps working. Every version extracts to a new runtime\<hash>, so the prompt and its
// rules come back per version, and the old paths' rules pile up.

var fwSeen sync.Map // sing-box path -> struct{}: the delayed second pass runs once per path

// psQuote makes s safe inside a single-quoted PowerShell string.
func psQuote(s string) string { return "'" + strings.ReplaceAll(s, "'", "''") + "'" }

// unblockSingBoxInbound removes inbound Block rules for exactly sbBin the first time this
// process launches that sing-box: right away and once more after a prompt had time to create
// them. The scan walks every firewall rule (slow with many rules), and ensureSingBoxAllowRule
// already keeps the prompt from appearing, so it is not repeated on every connect. Admin only;
// runs in the background.
func unblockSingBoxInbound(sbBin string) {
	if runtime.GOOS != "windows" || sbBin == "" {
		return
	}
	if _, seen := fwSeen.LoadOrStore(strings.ToLower(sbBin), struct{}{}); seen {
		return
	}
	passes := []time.Duration{0, 45 * time.Second}
	ps := fmt.Sprintf(`$p = %s
$n = 0
Get-NetFirewallApplicationFilter -ErrorAction SilentlyContinue |
  Where-Object { [Environment]::ExpandEnvironmentVariables($_.Program) -eq $p } |
  Get-NetFirewallRule -ErrorAction SilentlyContinue |
  Where-Object { $_.Direction -eq 'Inbound' -and $_.Action -eq 'Block' } |
  ForEach-Object { Remove-NetFirewallRule -Name $_.Name -ErrorAction SilentlyContinue; $n++ }
$n`, psQuote(sbBin))
	go func() {
		for _, wait := range passes {
			time.Sleep(wait)
			if out, err := runPSOutput(ps); err != nil {
				slog.Warn("firewall_unblock_failed", "err", err)
			} else if n := strings.TrimSpace(out); n != "" && n != "0" {
				slog.Info("firewall_unblock", "removed_block_rules", n)
			}
		}
	}()
}

var fwAllowed sync.Map // sing-box path -> struct{}: allow rule ensured in this process

// ensureSingBoxAllowRule adds an inbound Allow rule for exactly sbBin before sing-box starts.
// Windows only prompts for a program that has no rule yet, and sing-tun writes its own rule
// only after it has begun listening, so without this the prompt shows on every new version.
// The rule grants nothing sing-tun's own "Allow, Any profile" rule does not. Admin only;
// netsh is used because it is fast enough to run synchronously.
func ensureSingBoxAllowRule(sbBin string) {
	if runtime.GOOS != "windows" || sbBin == "" {
		return
	}
	key := strings.ToLower(sbBin)
	if _, done := fwAllowed.Load(key); done {
		return
	}
	name := "OzeVPN sing-box (" + filepath.Base(filepath.Dir(filepath.Dir(sbBin))) + ")"
	netsh := procutil.System32("netsh.exe")
	show := exec.Command(netsh, "advfirewall", "firewall", "show", "rule", "name="+name, "dir=in")
	procutil.HideWindow(show)
	if show.Run() != nil { // non-zero exit: no rule with that name yet
		add := exec.Command(netsh, "advfirewall", "firewall", "add", "rule", "name="+name, "dir=in",
			"action=allow", "program="+sbBin, "enable=yes", "profile=any")
		procutil.HideWindow(add)
		if out, err := add.CombinedOutput(); err != nil {
			slog.Warn("firewall_allow_failed", "err", err, "out", strings.TrimSpace(string(out)))
			return
		}
	}
	fwAllowed.Store(key, struct{}{})
}

// runtimeRuleFilter selects firewall rules whose program is one of OzeVPN's extracted binaries.
func runtimeRuleFilter(onlyMissing bool) string {
	cond := fmt.Sprintf(`$_.Program -match %s`, psQuote(runtimeChildPattern))
	if onlyMissing {
		cond += ` -and -not (Test-Path -LiteralPath ([Environment]::ExpandEnvironmentVariables($_.Program)))`
	}
	return `Get-NetFirewallApplicationFilter -ErrorAction SilentlyContinue | Where-Object { ` + cond +
		` } | Get-NetFirewallRule -ErrorAction SilentlyContinue | Remove-NetFirewallRule -ErrorAction SilentlyContinue`
}

func runPSOutput(script string) (string, error) {
	cmd := exec.Command(procutil.PowerShell(), "-NoProfile", "-NonInteractive", "-Command", script)
	procutil.HideWindow(cmd)
	out, err := cmd.Output()
	return string(out), err
}

// RemoveStaleRuntimeFirewallRules drops rules (Windows prompt and sing-tun ones) for runtime
// folders that no longer exist. Admin only.
func RemoveStaleRuntimeFirewallRules() error {
	if runtime.GOOS != "windows" {
		return nil
	}
	return runPS(runtimeRuleFilter(true))
}

// RemoveRuntimeFirewallRules drops every rule for OzeVPN's extracted binaries (uninstall).
func RemoveRuntimeFirewallRules() {
	if runtime.GOOS != "windows" {
		return
	}
	_ = runPS(runtimeRuleFilter(false))
}

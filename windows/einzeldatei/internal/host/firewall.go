package host

import (
	"context"
	"fmt"
	"os/exec"
	"strconv"
	"strings"
)

// FirewallRule beschreibt eine eingehende TCP-Freigabe fuer Program aus dem lokalen Subnetz.
type FirewallRule struct {
	Name    string
	Ports   []int
	Program string
}

// EnsureFirewallRule legt die Regel immer neu an: Eine gleichnamige kann fuer eine andere Version
// gelten, abgeschaltet sein oder sperren.
// Ein Fehlschlag ist kein Abbruchgrund — nur eine Warnung mit manuellem Hinweis. Meldet, ob
// die Regel danach besteht.
func EnsureFirewallRule(ctx context.Context, rule FirewallRule) bool {
	RemoveFirewallRule(ctx, rule.Name)
	if err := exec.CommandContext(ctx, "netsh", addFirewallRuleArgs(rule)...).Run(); err != nil {
		fmt.Printf("WARNUNG: Firewall-Regel konnte nicht automatisch gesetzt werden (%v). "+
			"Bitte eingehende Verbindungen auf TCP %s manuell erlauben.\n", err, portList(rule.Ports, " und "))
		return false
	}
	return true
}

// RemoveFirewallRule loescht alle Regeln dieses Namens und meldet, ob danach keine mehr besteht.
func RemoveFirewallRule(ctx context.Context, name string) bool {
	_ = exec.CommandContext(ctx, "netsh", "advfirewall", "firewall", "delete", "rule", "name="+name).Run()
	return !firewallRuleExists(ctx, name)
}

func firewallRuleExists(ctx context.Context, name string) bool {
	return exec.CommandContext(ctx, "netsh", "advfirewall", "firewall", "show", "rule", "name="+name).Run() == nil
}

func addFirewallRuleArgs(rule FirewallRule) []string {
	return []string{"advfirewall", "firewall", "add", "rule",
		"name=" + rule.Name, "dir=in", "action=allow", "protocol=TCP",
		"localport=" + portList(rule.Ports, ","), "remoteip=localsubnet", "profile=any",
		"program=" + rule.Program}
}

func portList(ports []int, sep string) string {
	parts := make([]string, len(ports))
	for i, p := range ports {
		parts[i] = strconv.Itoa(p)
	}
	return strings.Join(parts, sep)
}

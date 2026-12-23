package host

import (
	"context"
	"fmt"
	"os/exec"
	"strconv"
	"strings"
)

// FirewallRule beschreibt eine eingehende TCP-Freigabe aus dem lokalen Subnetz.
// Program leer heisst: die Regel gilt fuer jedes Programm.
type FirewallRule struct {
	Name    string
	Ports   []int
	Program string
}

// EnsureFirewallRule setzt die Regel idempotent. Eine Regel fuer ein Programm wird immer neu
// angelegt: Eine gleichnamige kann fuer eine andere Version gelten, abgeschaltet sein oder sperren.
// Ein Fehlschlag ist kein Abbruchgrund — nur eine Warnung mit manuellem Hinweis. Meldet, ob
// die Regel danach besteht.
func EnsureFirewallRule(ctx context.Context, rule FirewallRule) bool {
	if rule.Program != "" {
		RemoveFirewallRule(ctx, rule.Name)
	} else if firewallRuleExists(ctx, rule.Name) {
		return true
	}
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
	args := []string{"advfirewall", "firewall", "add", "rule",
		"name=" + rule.Name, "dir=in", "action=allow", "protocol=TCP",
		"localport=" + portList(rule.Ports, ","), "remoteip=localsubnet", "profile=any"}
	if rule.Program != "" {
		args = append(args, "program="+rule.Program)
	}
	return args
}

func portList(ports []int, sep string) string {
	parts := make([]string, len(ports))
	for i, p := range ports {
		parts[i] = strconv.Itoa(p)
	}
	return strings.Join(parts, sep)
}

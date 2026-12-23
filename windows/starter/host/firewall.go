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

// EnsureFirewallRule setzt die Regel idempotent. Eine gleichnamige Regel fuer ein anderes
// Programm, etwa eine aeltere Version, wird ersetzt. Ein Fehlschlag ist kein
// Abbruchgrund — nur eine Warnung mit manuellem Hinweis. Meldet, ob die Regel
// danach besteht.
func EnsureFirewallRule(ctx context.Context, rule FirewallRule) bool {
	switch existing, found := showFirewallRule(ctx, rule.Name); {
	case found && ruleNamesProgram(existing, rule.Program):
		return true
	case found:
		// Schlaegt das Loeschen fehl, bleibt die alte Regel neben der neuen stehen und schadet nicht.
		_ = exec.CommandContext(ctx, "netsh", "advfirewall", "firewall", "delete", "rule", "name="+rule.Name).Run()
	}
	if err := exec.CommandContext(ctx, "netsh", addFirewallRuleArgs(rule)...).Run(); err != nil {
		fmt.Printf("WARNUNG: Firewall-Regel konnte nicht automatisch gesetzt werden (%v). "+
			"Bitte eingehende Verbindungen auf TCP %s manuell erlauben.\n", err, portList(rule.Ports, " und "))
		return false
	}
	return true
}

func showFirewallRule(ctx context.Context, name string) (output string, found bool) {
	out, err := exec.CommandContext(ctx, "netsh", "advfirewall", "firewall", "show", "rule", "name="+name, "verbose").Output()
	return string(out), err == nil
}

// ruleNamesProgram sucht den Pfad in der Ausgabe von netsh, deren Beschriftung die Sprache von
// Windows hat. Ohne program genuegt jede gleichnamige Regel.
func ruleNamesProgram(output, program string) bool {
	return strings.Contains(strings.ToLower(output), strings.ToLower(program))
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

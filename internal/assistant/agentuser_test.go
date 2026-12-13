package assistant

import (
	"context"
	"slices"
	"testing"
)

// Commands nobody approved go through sudo as the agent user; approved ones stay with the service user.
func TestShellCommandUser(t *testing.T) {
	ctx := context.Background()
	defer func(f func() bool) { agentAvailable = f }(agentAvailable)

	agentAvailable = func() bool { return true }
	got := shellCommand(ctx, "cat /var/lib/vps-admin/x", true).Args
	want := []string{"sudo", "-n", "-H", "-u", AgentUser, "--", "/bin/sh", "-c", "cat /var/lib/vps-admin/x"}
	if !slices.Equal(got, want) {
		t.Fatalf("unattended: %q, want %q", got, want)
	}
	if got := shellCommand(ctx, "systemctl restart x", false).Args; !slices.Equal(got, []string{"sh", "-c", "systemctl restart x"}) {
		t.Fatalf("approved: %q", got)
	}

	// An install without the agent user keeps working as before
	agentAvailable = func() bool { return false }
	if got := shellCommand(ctx, "uptime", true).Args; !slices.Equal(got, []string{"sh", "-c", "uptime"}) {
		t.Fatalf("no agent user: %q", got)
	}
}

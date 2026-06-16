package remote

import (
	"strings"
	"testing"
)

func TestShutdownCommand(t *testing.T) {
	got := ShutdownCommand(30)
	if !strings.Contains(got, "shutdown /s") {
		t.Errorf("missing 'shutdown /s' in %q", got)
	}
	if !strings.Contains(got, "/t 30") {
		t.Errorf("missing '/t 30' in %q", got)
	}
}

func TestAbortCommand(t *testing.T) {
	if got := AbortCommand(); got != "shutdown /a" {
		t.Errorf("AbortCommand() = %q, want %q", got, "shutdown /a")
	}
}

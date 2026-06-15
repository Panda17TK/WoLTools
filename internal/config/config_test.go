package config

import "testing"

func TestLoadDefaultsAndOverrides(t *testing.T) {
	t.Setenv("WOL_TARGET_MAC", "4C:C5:D9:52:10:5E")
	t.Setenv("WOL_BROADCAST_ADDR", "192.168.1.255")
	t.Setenv("SSH_HOST", "winpc")
	t.Setenv("SSH_USER", "banti")
	t.Setenv("SSH_KEY_PATH", "/etc/wol-relay/id_ed25519")

	cfg, err := Load()
	if err != nil {
		t.Fatalf("Load() error: %v", err)
	}
	if cfg.TargetMAC != "4C:C5:D9:52:10:5E" {
		t.Errorf("TargetMAC = %q", cfg.TargetMAC)
	}
	if cfg.WolPort != 9 { // default
		t.Errorf("WolPort = %d, want 9", cfg.WolPort)
	}
	if cfg.ShutdownDelay != 30 { // default
		t.Errorf("ShutdownDelay = %d, want 30", cfg.ShutdownDelay)
	}
	if cfg.ListenAddr != ":8080" { // default
		t.Errorf("ListenAddr = %q, want :8080", cfg.ListenAddr)
	}
}

func TestLoadRejectsBadMAC(t *testing.T) {
	t.Setenv("WOL_TARGET_MAC", "not-a-mac")
	t.Setenv("WOL_BROADCAST_ADDR", "192.168.1.255")
	if _, err := Load(); err == nil {
		t.Fatal("expected error for invalid MAC, got nil")
	}
}

func TestLoadRequiresBroadcast(t *testing.T) {
	t.Setenv("WOL_TARGET_MAC", "4C:C5:D9:52:10:5E")
	t.Setenv("WOL_BROADCAST_ADDR", "")
	if _, err := Load(); err == nil {
		t.Fatal("expected error for empty broadcast addr, got nil")
	}
}

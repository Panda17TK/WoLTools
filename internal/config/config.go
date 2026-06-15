package config

import (
	"fmt"
	"net"
	"os"
	"strconv"
)

// Config はwol-relayの実行時設定。
type Config struct {
	ListenAddr    string // HTTP待受。本番はtailscale0のIP(例 "100.x.x.x:8080")
	TargetMAC     string // 起動対象のMAC
	BroadcastAddr string // LANのサブネット宛ブロードキャスト(例 "192.168.1.255")
	WolPort       int    // マジックパケット宛先ポート(慣習で7か9)
	SSHHost       string // シャットダウン先(Tailscale名 or LAN IP)
	SSHUser       string
	SSHKeyPath    string
	ShutdownDelay int // shutdown /t の秒数
}

func getenv(key, def string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return def
}

func getenvInt(key string, def int) (int, error) {
	v := os.Getenv(key)
	if v == "" {
		return def, nil
	}
	n, err := strconv.Atoi(v)
	if err != nil {
		return 0, fmt.Errorf("%s: %w", key, err)
	}
	return n, nil
}

// Load は環境変数から設定を読み、検証する。
func Load() (Config, error) {
	cfg := Config{
		ListenAddr:    getenv("LISTEN_ADDR", ":8080"),
		TargetMAC:     os.Getenv("WOL_TARGET_MAC"),
		BroadcastAddr: os.Getenv("WOL_BROADCAST_ADDR"),
		SSHHost:       os.Getenv("SSH_HOST"),
		SSHUser:       os.Getenv("SSH_USER"),
		SSHKeyPath:    os.Getenv("SSH_KEY_PATH"),
	}
	var err error
	if cfg.WolPort, err = getenvInt("WOL_PORT", 9); err != nil {
		return Config{}, err
	}
	if cfg.ShutdownDelay, err = getenvInt("SHUTDOWN_DELAY", 30); err != nil {
		return Config{}, err
	}
	if _, err := net.ParseMAC(cfg.TargetMAC); err != nil {
		return Config{}, fmt.Errorf("WOL_TARGET_MAC invalid: %w", err)
	}
	if cfg.BroadcastAddr == "" {
		return Config{}, fmt.Errorf("WOL_BROADCAST_ADDR is required")
	}
	return cfg, nil
}

package remote

import (
	"context"
	"fmt"
	"net"
	"os"
	"time"

	"golang.org/x/crypto/ssh"
)

// Shutdowner は対象機の電源操作を抽象化する(テスト容易性のため)。
type Shutdowner interface {
	Shutdown(ctx context.Context) error
	Abort(ctx context.Context) error
}

// ShutdownCommand は安全シャットダウン用のWindowsコマンドを返す。
func ShutdownCommand(delaySec int) string {
	return fmt.Sprintf(`shutdown /s /t %d /c "remote shutdown via wol-relay"`, delaySec)
}

// AbortCommand は猶予中のシャットダウンを取り消すコマンドを返す。
func AbortCommand() string {
	return "shutdown /a"
}

// SSHShutdowner は既存のWindows OpenSSHへSSHして電源操作を行う。
type SSHShutdowner struct {
	Host     string // "winpc" や "192.168.1.50"
	User     string
	KeyPath  string
	Port     int // 既定22
	DelaySec int
}

func (s SSHShutdowner) Shutdown(ctx context.Context) error {
	return s.run(ctx, ShutdownCommand(s.DelaySec))
}

func (s SSHShutdowner) Abort(ctx context.Context) error {
	return s.run(ctx, AbortCommand())
}

func (s SSHShutdowner) run(ctx context.Context, cmd string) error {
	key, err := os.ReadFile(s.KeyPath)
	if err != nil {
		return fmt.Errorf("read key: %w", err)
	}
	signer, err := ssh.ParsePrivateKey(key)
	if err != nil {
		return fmt.Errorf("parse key: %w", err)
	}
	port := s.Port
	if port == 0 {
		port = 22
	}
	cfg := &ssh.ClientConfig{
		User:            s.User,
		Auth:            []ssh.AuthMethod{ssh.PublicKeys(signer)},
		HostKeyCallback: ssh.InsecureIgnoreHostKey(), // tailnet限定前提
		Timeout:         10 * time.Second,
	}
	addr := net.JoinHostPort(s.Host, fmt.Sprintf("%d", port))
	client, err := ssh.Dial("tcp", addr, cfg)
	if err != nil {
		return fmt.Errorf("ssh dial %s: %w", addr, err)
	}
	defer client.Close()
	sess, err := client.NewSession()
	if err != nil {
		return fmt.Errorf("ssh session: %w", err)
	}
	defer sess.Close()
	if err := sess.Run(cmd); err != nil {
		return fmt.Errorf("run %q: %w", cmd, err)
	}
	return nil
}

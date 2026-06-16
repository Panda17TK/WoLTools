//go:build linux

package wol

import (
	"bytes"
	"net"
	"testing"
	"time"
)

func TestSendDeliversBytes(t *testing.T) {
	pc, err := net.ListenPacket("udp4", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	defer pc.Close()
	port := pc.LocalAddr().(*net.UDPAddr).Port

	payload := []byte{0xDE, 0xAD, 0xBE, 0xEF}
	if err := Send(payload, "127.0.0.1", port); err != nil {
		t.Fatalf("Send error: %v", err)
	}

	buf := make([]byte, 16)
	_ = pc.SetReadDeadline(time.Now().Add(2 * time.Second))
	n, _, err := pc.ReadFrom(buf)
	if err != nil {
		t.Fatalf("ReadFrom error: %v", err)
	}
	if !bytes.Equal(buf[:n], payload) {
		t.Fatalf("got % x, want % x", buf[:n], payload)
	}
}

func TestSendRejectsBadAddr(t *testing.T) {
	if err := Send([]byte{0x00}, "not-an-ip", 9); err == nil {
		t.Fatal("expected error for invalid broadcast addr")
	}
}

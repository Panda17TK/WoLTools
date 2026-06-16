package wol

import (
	"bytes"
	"net"
	"testing"
)

func TestBuildMagicPacket(t *testing.T) {
	mac, err := net.ParseMAC("4C:C5:D9:52:10:5E")
	if err != nil {
		t.Fatal(err)
	}
	pkt := BuildMagicPacket(mac)

	if len(pkt) != 102 {
		t.Fatalf("len = %d, want 102", len(pkt))
	}
	for i := 0; i < 6; i++ {
		if pkt[i] != 0xFF {
			t.Fatalf("header byte %d = 0x%02x, want 0xFF", i, pkt[i])
		}
	}
	for r := 0; r < 16; r++ {
		off := 6 + r*6
		if !bytes.Equal(pkt[off:off+6], mac) {
			t.Fatalf("repetition %d = % x, want % x", r, pkt[off:off+6], []byte(mac))
		}
	}
}

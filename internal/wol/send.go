//go:build linux

package wol

import (
	"fmt"
	"net"

	"golang.org/x/sys/unix"
)

// Send はUDPデータグラムをbroadcastAddr:portへ送る。
// SO_BROADCASTを有効化するためサブネット宛ブロードキャストに送信できる。
func Send(packet []byte, broadcastAddr string, port int) error {
	ip := net.ParseIP(broadcastAddr).To4()
	if ip == nil {
		return fmt.Errorf("invalid broadcast addr %q", broadcastAddr)
	}
	fd, err := unix.Socket(unix.AF_INET, unix.SOCK_DGRAM, 0)
	if err != nil {
		return fmt.Errorf("socket: %w", err)
	}
	defer unix.Close(fd)
	if err := unix.SetsockoptInt(fd, unix.SOL_SOCKET, unix.SO_BROADCAST, 1); err != nil {
		return fmt.Errorf("setsockopt SO_BROADCAST: %w", err)
	}
	addr := &unix.SockaddrInet4{Port: port}
	copy(addr.Addr[:], ip)
	if err := unix.Sendto(fd, packet, 0, addr); err != nil {
		return fmt.Errorf("sendto: %w", err)
	}
	return nil
}

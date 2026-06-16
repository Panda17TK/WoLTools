package wol

import "net"

// ParseMAC はMAC文字列をnet.HardwareAddrへ変換する薄いラッパ。
func ParseMAC(s string) (net.HardwareAddr, error) {
	return net.ParseMAC(s)
}

// BuildMagicPacket はWoLマジックパケット(0xFF×6 + MAC×16 = 102バイト)を返す。
func BuildMagicPacket(mac net.HardwareAddr) []byte {
	buf := make([]byte, 0, 6+16*6)
	// 1) 同期ストリーム: 0xFF を6バイト
	for i := 0; i < 6; i++ {
		buf = append(buf, 0xFF)
	}
	// 2) 対象MAC(6バイト)を16回
	for i := 0; i < 16; i++ {
		buf = append(buf, mac...)
	}
	return buf
}

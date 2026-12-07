package probes

import (
	"crypto/rand"
	"encoding/binary"
	"net"
	"time"
)

const stunMagicCookie uint32 = 0x2112A442

// QuerySTUNPublicIP performs a pure-Go RFC 5389 UDP STUN Binding Request
// to discover the real public IP exposed over raw UDP (equivalent to WebRTC srflx).
func QuerySTUNPublicIP(server string, timeout time.Duration) string {
	conn, err := net.DialTimeout("udp4", server, timeout)
	if err != nil {
		return ""
	}
	defer conn.Close()
	_ = conn.SetDeadline(time.Now().Add(timeout))

	// Build 20-byte STUN Binding Request header
	req := make([]byte, 20)
	binary.BigEndian.PutUint16(req[0:2], 0x0001) // Binding Request
	binary.BigEndian.PutUint16(req[2:4], 0)      // Message Length
	binary.BigEndian.PutUint32(req[4:8], stunMagicCookie)
	_, _ = rand.Read(req[8:20]) // 12-byte Transaction ID

	if _, err := conn.Write(req); err != nil {
		return ""
	}

	buf := make([]byte, 512)
	n, err := conn.Read(buf)
	if err != nil || n < 20 {
		return ""
	}
	if binary.BigEndian.Uint16(buf[0:2]) != 0x0101 { // Binding Success Response
		return ""
	}

	msgLen := int(binary.BigEndian.Uint16(buf[2:4]))
	if 20+msgLen > n {
		msgLen = n - 20
	}

	pos := 20
	end := 20 + msgLen
	for pos+4 <= end {
		attrType := binary.BigEndian.Uint16(buf[pos : pos+2])
		attrLen := int(binary.BigEndian.Uint16(buf[pos+2 : pos+4]))
		pos += 4
		if pos+attrLen > end {
			break
		}
		val := buf[pos : pos+attrLen]

		// 0x0020 = XOR-MAPPED-ADDRESS, 0x0001 = MAPPED-ADDRESS
		if (attrType == 0x0020 || attrType == 0x0001) && attrLen >= 8 && val[1] == 0x01 {
			ip := make(net.IP, 4)
			copy(ip, val[4:8])
			if attrType == 0x0020 {
				var cookie [4]byte
				binary.BigEndian.PutUint32(cookie[:], stunMagicCookie)
				for i := 0; i < 4; i++ {
					ip[i] ^= cookie[i]
				}
			}
			return ip.String()
		}

		// Attributes are padded to 4-byte boundaries
		pad := (4 - (attrLen % 4)) % 4
		pos += attrLen + pad
	}
	return ""
}

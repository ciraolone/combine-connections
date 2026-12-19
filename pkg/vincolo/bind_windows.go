//go:build windows

package vincolo

import (
	"encoding/binary"
	"net"
	"syscall"
)

const opzioneIPUnicastIF = 31 // IP_UNICAST_IF su Windows (ordine big-endian)

func CreaDialerVincolato(scheda *net.Interface, ipLocale net.IP) *net.Dialer {
	var be [4]byte
	binary.BigEndian.PutUint32(be[:], uint32(scheda.Index))
	valoreOpzione := int(int32(binary.LittleEndian.Uint32(be[:])))

	return &net.Dialer{
		LocalAddr: &net.TCPAddr{IP: ipLocale},
		Control: func(network, address string, c syscall.RawConn) error {
			var errOp error
			if err := c.Control(func(fd uintptr) {
				errOp = syscall.SetsockoptInt(syscall.Handle(fd), syscall.IPPROTO_IP, opzioneIPUnicastIF, valoreOpzione)
				_ = syscall.SetsockoptInt(syscall.Handle(fd), syscall.SOL_SOCKET, syscall.SO_SNDBUF, 128*1024)
				_ = syscall.SetsockoptInt(syscall.Handle(fd), syscall.SOL_SOCKET, syscall.SO_RCVBUF, 8*1024*1024)
			}); err != nil {
				return err
			}
			return errOp
		},
	}
}

func OttimizzaSocketServer(conn net.Conn) {}

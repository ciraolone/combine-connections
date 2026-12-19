//go:build darwin

package vincolo

import (
	"net"
	"syscall"
)

const opzioneIPBoundIF = 25 // IP_BOUND_IF su macOS (ordine nativo)

func CreaDialerVincolato(scheda *net.Interface, ipLocale net.IP) *net.Dialer {
	indice := scheda.Index
	return &net.Dialer{
		LocalAddr: &net.TCPAddr{IP: ipLocale},
		Control: func(network, address string, c syscall.RawConn) error {
			var errOp error
			if err := c.Control(func(fd uintptr) {
				errOp = syscall.SetsockoptInt(int(fd), syscall.IPPROTO_IP, opzioneIPBoundIF, indice)
				_ = syscall.SetsockoptInt(int(fd), syscall.SOL_SOCKET, syscall.SO_SNDBUF, 128*1024)
				_ = syscall.SetsockoptInt(int(fd), syscall.SOL_SOCKET, syscall.SO_RCVBUF, 8*1024*1024)
			}); err != nil {
				return err
			}
			return errOp
		},
	}
}

func OttimizzaSocketServer(conn net.Conn) {}

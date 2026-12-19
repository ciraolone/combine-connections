//go:build linux

package vincolo

import (
	"net"
	"syscall"
)

const (
	opzioneTCPCongestion   = 13 // TCP_CONGESTION in <linux/tcp.h>
	opzioneTCPNotsentLowat = 25 // TCP_NOTSENT_LOWAT in <linux/tcp.h>
)

func CreaDialerVincolato(scheda *net.Interface, ipLocale net.IP) *net.Dialer {
	nomeScheda := scheda.Name
	return &net.Dialer{
		LocalAddr: &net.TCPAddr{IP: ipLocale},
		Control: func(network, address string, c syscall.RawConn) error {
			var errOp error
			if err := c.Control(func(fd uintptr) {
				errOp = syscall.SetsockoptString(int(fd), syscall.SOL_SOCKET, syscall.SO_BINDTODEVICE, nomeScheda)
				_ = syscall.SetsockoptInt(int(fd), syscall.SOL_SOCKET, syscall.SO_SNDBUF, 128*1024)
				_ = syscall.SetsockoptInt(int(fd), syscall.SOL_SOCKET, syscall.SO_RCVBUF, 8*1024*1024)
			}); err != nil {
				return err
			}
			return errOp
		},
	}
}

func OttimizzaSocketServer(conn net.Conn) {
	tc, ok := conn.(*net.TCPConn)
	if !ok {
		return
	}
	raw, err := tc.SyscallConn()
	if err != nil {
		return
	}
	_ = raw.Control(func(fd uintptr) {
		_ = syscall.SetsockoptString(int(fd), syscall.IPPROTO_TCP, opzioneTCPCongestion, "bbr")
		_ = syscall.SetsockoptInt(int(fd), syscall.IPPROTO_TCP, opzioneTCPNotsentLowat, 128*1024)
	})
}

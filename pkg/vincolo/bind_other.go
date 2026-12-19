//go:build !linux && !windows && !darwin

package vincolo

import "net"

func CreaDialerVincolato(scheda *net.Interface, ipLocale net.IP) *net.Dialer {
	return &net.Dialer{LocalAddr: &net.TCPAddr{IP: ipLocale}}
}

func OttimizzaSocketServer(conn net.Conn) {}

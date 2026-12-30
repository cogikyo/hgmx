//go:build !unix

package server

import "net"

// Listen ignores name and binds addr over TCP.
func Listen(name, addr string) (net.Listener, error) {
	return net.Listen("tcp", addr)
}

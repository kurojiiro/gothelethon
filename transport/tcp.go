package transport

import "net"

// TCPTransport handles raw TCP communication.
type TCPTransport struct {
	conn net.Conn
}

// Dial opens a TCP connection to Telegram DC.
func (t *TCPTransport) Dial(addr string) error {
	// TODO: implement DC selection
	return nil
}

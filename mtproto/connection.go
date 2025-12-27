package mtproto

// Connection handles the low-level MTProto connection.
type Connection struct {
	// TCP connection, encryption keys, etc.
}

// Connect establishes a connection to Telegram DC.
func (c *Connection) Connect() error {
	// TODO: implement TCP + encryption handshake
	return nil
}

package client

// Option allows configuring the client.
type Option func(*Client)

// WithSession allows injecting an existing session.
func WithSession(s any) Option {
	return func(c *Client) {
		// Placeholder for future session injection
		_ = s
	}
}

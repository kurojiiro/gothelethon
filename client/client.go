package client

import (
	"github.com/kurojiiro/gotelethon/auth"
	"github.com/kurojiiro/gotelethon/mtproto"
)

// Client is the main entry point of the library.
// It holds configuration, session and protocol state.
type Client struct {
	apiID   int
	apiHash string

	session *mtproto.Session
	auth    *auth.Manager
}

// New creates a new Telegram client.
func New(apiID int, apiHash string, opts ...Option) (*Client, error) {
	c := &Client{
		apiID:   apiID,
		apiHash: apiHash,
	}

	for _, opt := range opts {
		opt(c)
	}

	c.session = mtproto.NewSession(apiID, apiHash)
	c.auth = auth.NewManager(c.session)

	return c, nil
}

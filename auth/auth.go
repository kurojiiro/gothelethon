package auth

import (
	"errors"
	"fmt"

	"github.com/yourusername/gotelethon/mtproto"
)

// Manager handles authentication logic.
type Manager struct {
	session *mtproto.Session
}

// NewManager creates a new authentication manager.
func NewManager(session *mtproto.Session) *Manager {
	return &Manager{session: session}
}

// Login performs user authentication using phone number.
// This is a simplified placeholder for MTProto auth flow.
func (m *Manager) Login(phone string) error {
	if phone == "" {
		return errors.New("phone number is required")
	}

	// Step 1: request login code
	err := m.session.RequestCode(phone)
	if err != nil {
		return err
	}

	// Step 2: read code from stdin (temporary)
	var code string
	fmt.Print("Enter Telegram login code: ")
	fmt.Scan(&code)

	// Step 3: complete authentication
	return m.session.SignIn(phone, code)
}

package mtproto

// Session represents a Telegram MTProto session.
type Session struct {
	apiID   int
	apiHash string

	authorized bool
}

// NewSession initializes a new MTProto session.
func NewSession(apiID int, apiHash string) *Session {
	return &Session{
		apiID:   apiID,
		apiHash: apiHash,
	}
}

// RequestCode asks Telegram to send a login code.
func (s *Session) RequestCode(phone string) error {
	// TODO: implement MTProto auth.sendCode
	return nil
}

// SignIn completes the authentication.
func (s *Session) SignIn(phone, code string) error {
	// TODO: implement MTProto auth.signIn
	s.authorized = true
	return nil
}

// IsAuthorized returns true if user is logged in.
func (s *Session) IsAuthorized() bool {
	return s.authorized
}

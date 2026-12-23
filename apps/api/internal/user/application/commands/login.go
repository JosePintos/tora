package commands

type LoginCommand struct {
	Username string
	Password string
	// ClientIP is the visitor's address, taken from the connection or from
	// CloudFront, never from the visitor's own input.
	ClientIP string
}

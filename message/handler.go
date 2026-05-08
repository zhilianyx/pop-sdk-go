package message

// MessageHandler processes business messages received from the PDD message server.
// Return a non-nil error to signal processing failure; the client will send a Fail ACK.
type MessageHandler interface {
	OnMessage(msg *Message) error
}

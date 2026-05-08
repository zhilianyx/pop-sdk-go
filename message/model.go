package message

// CommandType identifies the type of a WebSocket message from the PDD server.
type CommandType string

const (
	CommandHeartBeat CommandType = "HeartBeat"
	CommandAck       CommandType = "Ack"
	CommandFail      CommandType = "Fail"
	CommandCommon    CommandType = "Common"
)

// Message is the business payload inside a ServerMessage.
type Message struct {
	Type    string `json:"type"`
	MallID  int64  `json:"mallID"`
	Content string `json:"content"`
}

// ServerMessage is the top-level frame received from the PDD message server.
type ServerMessage struct {
	ID          int64       `json:"id"`
	AppID       int64       `json:"appId"`
	CommandType CommandType `json:"commandType"`
	Time        int64       `json:"time"`
	SendTime    int64       `json:"sendTime"`
	Message     *Message    `json:"message"`
}

// AckMessage is sent back to the server to acknowledge a received message.
type AckMessage struct {
	ID          int64       `json:"id"`
	CommandType CommandType `json:"commandType"`
	Time        int64       `json:"time"`
	SendTime    int64       `json:"sendTime"`
	Type        string      `json:"type"`
	MallID      int64       `json:"mallID"`
	FailReason  string      `json:"failReason,omitempty"`
}

// HeartBeatMessage is sent to the server on a 5-second interval to keep the connection alive.
type HeartBeatMessage struct {
	ID          int64       `json:"id"`
	CommandType CommandType `json:"commandType"`
	Time        int64       `json:"time"`
	Version     string      `json:"version"`
}

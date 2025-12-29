package signaling

import "encoding/json"

// Envelope is the only thing transported over the WS connection.
type Envelope struct {
	Type   MessageType      `json:"type"`
	RoomID string           `json:"roomId,omitempty"`
	From   string           `json:"from,omitempty"`
	To     string           `json:"to,omitempty"`
	Data   *json.RawMessage `json:"data,omitempty"`
	ReqID  string           `json:"reqId,omitempty"` // optional: client correlation
}

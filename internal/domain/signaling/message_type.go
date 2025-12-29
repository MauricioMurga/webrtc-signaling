package signaling

// MessageType defines the kind of signaling message exchanged over WS.
type MessageType string

const (
	// lifecycle
	TypeJoin  MessageType = "join"
	TypeLeave MessageType = "leave"

	// webrtc signaling
	TypeOffer     MessageType = "offer"
	TypeAnswer    MessageType = "answer"
	TypeCandidate MessageType = "candidate"

	// server events
	TypePeerJoined MessageType = "peer_joined"
	TypePeerLeft   MessageType = "peer_left"

	// errors
	TypeError MessageType = "error"
)

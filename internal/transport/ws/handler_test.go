package ws

import (
	"context"
	"encoding/json"
	"io"
	"log/slog"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/gorilla/websocket"

	"github.com/MauricioMurga/webrtc-signaling/internal/domain/signaling"
	"github.com/MauricioMurga/webrtc-signaling/internal/service/rooms"
)

func TestHandler_JoinAckAndPeerJoinedEvent(t *testing.T) {
	t.Parallel()

	srv, wsURL := newWSTestServer(t)
	defer srv.Close()

	// Connect peer A
	a := mustDialWS(t, wsURL)
	defer a.Close()

	roomID := "room-1"
	sendEnvelope(t, a, signaling.Envelope{
		Type:   signaling.TypeJoin,
		RoomID: roomID,
	})

	// A should receive join ack with its peerId and empty peers list
	aAck := readEnvelope(t, a, 2*time.Second)
	if aAck.Type != signaling.TypeJoin {
		t.Fatalf("A ack type got %q want %q", aAck.Type, signaling.TypeJoin)
	}
	if aAck.RoomID != roomID {
		t.Fatalf("A ack roomId got %q want %q", aAck.RoomID, roomID)
	}
	peerA := mustExtractPeerID(t, aAck)
	if peerA == "" {
		t.Fatalf("expected peerId in A ack")
	}
	peersA := mustExtractPeers(t, aAck)
	if len(peersA) != 0 {
		t.Fatalf("expected empty peers for first join, got %v", peersA)
	}

	// Connect peer B
	b := mustDialWS(t, wsURL)
	defer b.Close()

	sendEnvelope(t, b, signaling.Envelope{
		Type:   signaling.TypeJoin,
		RoomID: roomID,
	})

	// A should receive peer_joined about B
	aEvt := readEnvelope(t, a, 2*time.Second)
	if aEvt.Type != signaling.TypePeerJoined {
		t.Fatalf("A event type got %q want %q", aEvt.Type, signaling.TypePeerJoined)
	}
	peerBFromEvt := mustExtractPeerID(t, aEvt)
	if peerBFromEvt == "" || peerBFromEvt == peerA {
		t.Fatalf("expected peer_joined peerId != A; got %q (A=%q)", peerBFromEvt, peerA)
	}

	// B should receive join ack listing A
	bAck := readEnvelope(t, b, 2*time.Second)
	if bAck.Type != signaling.TypeJoin {
		t.Fatalf("B ack type got %q want %q", bAck.Type, signaling.TypeJoin)
	}
	peerB := mustExtractPeerID(t, bAck)
	if peerB == "" {
		t.Fatalf("expected peerId in B ack")
	}
	peersB := mustExtractPeers(t, bAck)
	if len(peersB) != 1 || peersB[0] != peerA {
		t.Fatalf("expected peers=[%q], got %v", peerA, peersB)
	}

	_ = peerB // used later in other tests maybe
}

func TestHandler_RouteOffer(t *testing.T) {
	t.Parallel()

	srv, wsURL := newWSTestServer(t)
	defer srv.Close()

	a := mustDialWS(t, wsURL)
	defer a.Close()

	b := mustDialWS(t, wsURL)
	defer b.Close()

	roomID := "room-1"

	// A join
	sendEnvelope(t, a, signaling.Envelope{Type: signaling.TypeJoin, RoomID: roomID})
	aAck := readEnvelope(t, a, 2*time.Second)
	peerA := mustExtractPeerID(t, aAck)

	// B join
	sendEnvelope(t, b, signaling.Envelope{Type: signaling.TypeJoin, RoomID: roomID})

	// A will receive peer_joined (B)
	_ = readEnvelope(t, a, 2*time.Second)

	// B ack tells us its peerId; peers include A
	bAck := readEnvelope(t, b, 2*time.Second)
	peerB := mustExtractPeerID(t, bAck)
	if peerA == peerB {
		t.Fatalf("expected different peer IDs A=%q B=%q", peerA, peerB)
	}

	// Send offer from A -> B
	sendEnvelope(t, a, signaling.Envelope{
		Type:   signaling.TypeOffer,
		RoomID: roomID,
		To:     peerB,
		Data:   rawJSON(t, map[string]any{"sdp": "v=0", "type": "offer"}),
	})

	// B should receive offer with From set by server
	got := readEnvelope(t, b, 2*time.Second)
	if got.Type != signaling.TypeOffer {
		t.Fatalf("B got type %q want %q", got.Type, signaling.TypeOffer)
	}
	if got.RoomID != roomID {
		t.Fatalf("B got roomId %q want %q", got.RoomID, roomID)
	}
	if got.From != peerA {
		t.Fatalf("B got from %q want %q", got.From, peerA)
	}
	if got.To != peerB {
		t.Fatalf("B got to %q want %q", got.To, peerB)
	}
	if got.Data == nil {
		t.Fatalf("expected data payload")
	}
}

func TestHandler_InvalidMessage_ReturnsError(t *testing.T) {
	t.Parallel()

	srv, wsURL := newWSTestServer(t)
	defer srv.Close()

	c := mustDialWS(t, wsURL)
	defer c.Close()

	// Send invalid JSON
	if err := c.WriteMessage(websocket.TextMessage, []byte(`{nope`)); err != nil {
		t.Fatalf("WriteMessage: %v", err)
	}

	got := readEnvelope(t, c, 2*time.Second)
	if got.Type != signaling.TypeError {
		t.Fatalf("got type %q want %q", got.Type, signaling.TypeError)
	}
}

func TestHandler_Disconnect_SendsPeerLeft(t *testing.T) {
	t.Parallel()

	srv, wsURL := newWSTestServer(t)
	defer srv.Close()

	a := mustDialWS(t, wsURL)
	defer a.Close()

	b := mustDialWS(t, wsURL)
	// NOTE: we will close b to simulate disconnect

	roomID := "room-1"

	sendEnvelope(t, a, signaling.Envelope{Type: signaling.TypeJoin, RoomID: roomID})
	aAck := readEnvelope(t, a, 2*time.Second)
	_ = mustExtractPeerID(t, aAck)

	sendEnvelope(t, b, signaling.Envelope{Type: signaling.TypeJoin, RoomID: roomID})

	// A gets peer_joined
	_ = readEnvelope(t, a, 2*time.Second)

	// B gets ack
	_ = readEnvelope(t, b, 2*time.Second)

	// Now disconnect B
	_ = b.Close()

	// A should eventually receive peer_left
	got := readEnvelope(t, a, 2*time.Second)
	if got.Type != signaling.TypePeerLeft {
		t.Fatalf("got type %q want %q", got.Type, signaling.TypePeerLeft)
	}
	leftID := mustExtractPeerID(t, got)
	if leftID == "" {
		t.Fatalf("expected peerId in peer_left event")
	}
}

/* ---------- helpers ---------- */

func newWSTestServer(t *testing.T) (*httptest.Server, string) {
	t.Helper()

	log := slog.New(slog.NewTextHandler(io.Discard, &slog.HandlerOptions{}))
	mgr := rooms.NewManager(log)
	h := NewHandler(log, mgr)

	srv := httptest.NewServer(h)

	wsURL := "ws" + strings.TrimPrefix(srv.URL, "http")
	return srv, wsURL
}

func mustDialWS(t *testing.T, wsURL string) *websocket.Conn {
	t.Helper()

	d := websocket.Dialer{
		HandshakeTimeout: 2 * time.Second,
	}

	conn, _, err := d.Dial(wsURL, nil)
	if err != nil {
		t.Fatalf("Dial: %v", err)
	}
	return conn
}

func sendEnvelope(t *testing.T, c *websocket.Conn, env signaling.Envelope) {
	t.Helper()

	b, err := json.Marshal(env)
	if err != nil {
		t.Fatalf("Marshal: %v", err)
	}
	if err := c.WriteMessage(websocket.TextMessage, b); err != nil {
		t.Fatalf("WriteMessage: %v", err)
	}
}

func readEnvelope(t *testing.T, c *websocket.Conn, timeout time.Duration) signaling.Envelope {
	t.Helper()

	_ = c.SetReadDeadline(time.Now().Add(timeout))

	_, raw, err := c.ReadMessage()
	if err != nil {
		t.Fatalf("ReadMessage: %v", err)
	}

	var env signaling.Envelope
	if err := json.Unmarshal(raw, &env); err != nil {
		t.Fatalf("Unmarshal envelope: %v; raw=%s", err, string(raw))
	}
	return env
}

func rawJSON(t *testing.T, v any) *json.RawMessage {
	t.Helper()
	b, err := json.Marshal(v)
	if err != nil {
		t.Fatalf("Marshal rawJSON: %v", err)
	}
	rm := json.RawMessage(b)
	return &rm
}

func mustExtractPeerID(t *testing.T, env signaling.Envelope) string {
	t.Helper()
	if env.Data == nil {
		t.Fatalf("missing Data for %q", env.Type)
	}
	var payload struct {
		PeerID string `json:"peerId"`
	}
	if err := json.Unmarshal(*env.Data, &payload); err != nil {
		t.Fatalf("Unmarshal Data: %v", err)
	}
	return payload.PeerID
}

func mustExtractPeers(t *testing.T, env signaling.Envelope) []string {
	t.Helper()
	if env.Data == nil {
		t.Fatalf("missing Data for %q", env.Type)
	}
	var payload struct {
		Peers []string `json:"peers"`
	}
	if err := json.Unmarshal(*env.Data, &payload); err != nil {
		t.Fatalf("Unmarshal Data: %v", err)
	}
	// peers can be nil or empty; normalize to empty slice
	if payload.Peers == nil {
		return []string{}
	}
	return payload.Peers
}

var _ = context.Background // keep for future test expansions

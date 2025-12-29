package ws

import (
	"encoding/json"
	"errors"
	"log/slog"
	"net/http"
	"sync/atomic"
	"time"

	"github.com/gorilla/websocket"

	"github.com/MauricioMurga/webrtc-signaling/internal/domain/signaling"
	"github.com/MauricioMurga/webrtc-signaling/internal/service/rooms"
)

type Handler struct {
	log *slog.Logger
	mgr *rooms.Manager

	upgrader websocket.Upgrader
	idSeq    atomic.Uint64
}

func NewHandler(log *slog.Logger, mgr *rooms.Manager) *Handler {
	return &Handler{
		log:      log,
		mgr:      mgr,
		upgrader: newUpgrader(),
	}
}

func (h *Handler) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	conn, err := h.upgrader.Upgrade(w, r, nil)
	if err != nil {
		h.log.Warn("ws upgrade failed", "err", err)
		return
	}
	defer conn.Close()

	peerID := h.nextPeerID()
	h.log.Info("ws connected", "peerId", peerID, "remote", r.RemoteAddr)

	// Basic WS limits (tune later)
	conn.SetReadLimit(1 << 20) // 1MB
	_ = conn.SetReadDeadline(time.Now().Add(60 * time.Second))
	conn.SetPongHandler(func(string) error {
		_ = conn.SetReadDeadline(time.Now().Add(60 * time.Second))
		return nil
	})

	// write is serialized by gorilla if you do it from one goroutine.
	// We'll keep it simple: direct writes behind a mutex in Peer.
	var roomID string

	sendFn := func(b []byte) error {
		return conn.WriteMessage(websocket.TextMessage, b)
	}

	peer := rooms.NewPeer(peerID, sendFn)

	for {
		_, raw, err := conn.ReadMessage()
		if err != nil {
			break
		}

		var env signaling.Envelope
		if err := json.Unmarshal(raw, &env); err != nil {
			_ = peer.Send(mustJSON(signaling.Envelope{
				Type: signaling.TypeError,
				Data: rawMsg(`{"message":"invalid json"}`),
			}))
			continue
		}

		if err := env.ValidateClientToServer(); err != nil {
			_ = peer.Send(mustJSON(signaling.Envelope{
				Type: signaling.TypeError,
				Data: rawMsg(`{"message":"invalid message","detail":"` + escape(err.Error()) + `"}`),
			}))
			continue
		}

		switch env.Type {
		case signaling.TypeJoin:
			// Join room (idempotent for MVP: last join wins)
			roomID = env.RoomID
			room := h.mgr.GetOrCreate(roomID)
			room.AddPeer(peer)

			// notify others
			h.notifyPeerJoined(room, peerID)

			// ack join with your peerId + current peers
			_ = peer.Send(mustJSON(signaling.Envelope{
				Type:   signaling.TypeJoin,
				RoomID: roomID,
				From:   "server",
				Data:   mustRawJSON(map[string]any{"peerId": peerID, "peers": room.PeerIDs(peerID)}),
			}))

		case signaling.TypeLeave:
			h.leaveRoom(roomID, peerID)
			roomID = ""

		case signaling.TypeOffer, signaling.TypeAnswer, signaling.TypeCandidate:
			if roomID == "" {
				_ = peer.Send(mustJSON(signaling.Envelope{
					Type: signaling.TypeError,
					Data: rawMsg(`{"message":"not in a room"}`),
				}))
				continue
			}
			h.route(roomID, peerID, env)

		default:
			_ = peer.Send(mustJSON(signaling.Envelope{
				Type: signaling.TypeError,
				Data: rawMsg(`{"message":"unsupported type"}`),
			}))
		}
	}

	h.log.Info("ws disconnected", "peerId", peerID, "roomId", roomID)
	if roomID != "" {
		h.leaveRoom(roomID, peerID)
	}
}

func (h *Handler) route(roomID, from string, env signaling.Envelope) {
	room, ok := h.mgr.Get(roomID)
	if !ok {
		return
	}

	dst, ok := room.GetPeer(env.To)
	if !ok {
		return
	}

	// Forward with From set server-side
	env.From = from
	env.RoomID = roomID

	b, err := json.Marshal(env)
	if err != nil {
		return
	}
	_ = dst.Send(b)
}

func (h *Handler) leaveRoom(roomID, peerID string) {
	if roomID == "" {
		return
	}
	room, ok := h.mgr.Get(roomID)
	if !ok {
		return
	}
	room.RemovePeer(peerID)
	h.notifyPeerLeft(room, peerID)
	h.mgr.RemoveIfEmpty(roomID)
}

func (h *Handler) notifyPeerJoined(room *rooms.Room, peerID string) {
	msg := mustJSON(signaling.Envelope{
		Type: signaling.TypePeerJoined,
		Data: mustRawJSON(map[string]any{"peerId": peerID}),
	})
	for _, id := range room.PeerIDs(peerID) {
		if p, ok := room.GetPeer(id); ok {
			_ = p.Send(msg)
		}
	}
}

func (h *Handler) notifyPeerLeft(room *rooms.Room, peerID string) {
	msg := mustJSON(signaling.Envelope{
		Type: signaling.TypePeerLeft,
		Data: mustRawJSON(map[string]any{"peerId": peerID}),
	})
	for _, id := range room.PeerIDs("") {
		if p, ok := room.GetPeer(id); ok {
			_ = p.Send(msg)
		}
	}
}

func (h *Handler) nextPeerID() string {
	n := h.idSeq.Add(1)
	// simple deterministic ID for MVP; can swap to UUID later
	return "p" + itoa(n)
}

/* --- helpers (keep MVP simple) --- */

func mustJSON(v any) []byte {
	b, _ := json.Marshal(v)
	return b
}

func mustRawJSON(v any) *json.RawMessage {
	b, _ := json.Marshal(v)
	rm := json.RawMessage(b)
	return &rm
}

func rawMsg(s string) *json.RawMessage {
	rm := json.RawMessage([]byte(s))
	return &rm
}

func escape(s string) string {
	// tiny escape for embedding in JSON string; for MVP only.
	out := make([]byte, 0, len(s))
	for i := 0; i < len(s); i++ {
		switch s[i] {
		case '"':
			out = append(out, '\\', '"')
		case '\\':
			out = append(out, '\\', '\\')
		case '\n':
			out = append(out, '\\', 'n')
		default:
			out = append(out, s[i])
		}
	}
	return string(out)
}

func itoa(n uint64) string {
	// fast tiny uint64 -> string (no fmt)
	if n == 0 {
		return "0"
	}
	var buf [20]byte
	i := len(buf)
	for n > 0 {
		i--
		buf[i] = byte('0' + (n % 10))
		n /= 10
	}
	return string(buf[i:])
}

var _ = errors.New // keep for future typed errors

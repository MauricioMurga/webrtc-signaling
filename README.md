# WebRTC Signaling Server (Go)

A minimal, developer-friendly **WebRTC signaling server** written in Go, using WebSockets.

This project focuses on **clarity, correctness, and extensibility** over features. It is intentionally small: one binary, in-memory state, no external dependencies beyond Gorilla WebSocket.

Ideal for:
- learning / experimenting with WebRTC signaling
- small demos and prototypes
- embedding into a larger system later

---

## Features (MVP)

- WebSocket-based signaling
- Room management (join / leave)
- Peer discovery (`peer_joined`, `peer_left`)
- WebRTC message routing:
  - `offer`
  - `answer`
  - `candidate`
- Server-assigned peer IDs
- Strict message validation
- Thread-safe room & peer management
- Fully covered by unit + integration tests

---

## Project Structure

```
.
├── cmd/
│   └── main.go              # application entrypoint
├── internal/
│   ├── domain/
│   │   └── signaling/       # protocol definitions & validation
│   ├── service/
│   │   └── rooms/           # room / peer domain logic
│   ├── transport/
│   │   └── ws/              # WebSocket handler
│   └── infra/
│       ├── config/          # config loading (MVP)
│       └── logger/          # slog setup
├── go.mod
├── go.sum
└── Makefile
```

This follows a **clean-ish architecture**:
- domain logic is transport-agnostic
- WebSocket layer is thin
- no globals, no magic state

---

## Protocol

All messages exchanged over WebSocket use a single envelope:

```json
{
  "type": "offer",
  "roomId": "room-1",
  "from": "p1",
  "to": "p2",
  "data": { "...": "..." },
  "reqId": "optional-correlation-id"
}
```

### Message Types

Client → Server:
- `join`
- `leave`
- `offer`
- `answer`
- `candidate`

Server → Client:
- `join` (ack)
- `peer_joined`
- `peer_left`
- `error`

### Join Flow

1. Client sends:
   ```json
   { "type": "join", "roomId": "room-1" }
   ```

2. Server replies:
   ```json
   {
     "type": "join",
     "roomId": "room-1",
     "from": "server",
     "data": {
       "peerId": "p1",
       "peers": []
     }
   }
   ```

3. Other peers receive:
   ```json
   {
     "type": "peer_joined",
     "data": { "peerId": "p2" }
   }
   ```

---

## Running Locally

### Requirements
- Go 1.22+ (recommended)
- `golangci-lint` (optional, for linting)

### Install dependencies
```bash
make install
```

### Run the server
```bash
make run
```

### Run tests
```bash
make test
```

### Run tests with race detector (recommended)
```bash
go test -race ./...
```

---

## Design Notes

- **In-memory only**: rooms and peers live in memory (by design for MVP)
- **Single process**: no clustering or persistence yet
- **No auth**: peers are anonymous
- **Deterministic peer IDs**: simple incrementing IDs (`p1`, `p2`, …)

These are deliberate tradeoffs to keep the core logic obvious and correct.

---

## What This Is *Not* (Yet)

- ❌ TURN / STUN server
- ❌ Media server
- ❌ Persistent rooms
- ❌ Horizontal scaling
- ❌ Authentication / authorization

Those can be layered on later without rewriting the core.

---

## Roadmap (Ideas)

- Ping / pong keepalive tuning
- Room capacity limits
- Auth hooks
- Pluggable storage for rooms
- OpenAPI / protocol documentation
- Client SDK examples (JS)

---

## License

MIT

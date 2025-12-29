# Changelog

All notable changes to this project will be documented in this file.

The format is based on [Keep a Changelog](https://keepachangelog.com/en/1.1.0/),
and this project adheres to [Semantic Versioning](https://semver.org/spec/v2.0.0.html).

## [Unreleased]

### Added
- (placeholder)

### Changed
- (placeholder)

### Fixed
- (placeholder)

---

## [0.1.0] - 2025-12-29

### Added
- WebSocket signaling handler (`/ws`) using Gorilla WebSocket.
- Signaling envelope and message types (`join`, `leave`, `offer`, `answer`, `candidate`).
- Client → server message validation with explicit errors.
- In-memory room and peer management with concurrency-safe operations.
- Server events: `peer_joined`, `peer_left`, `error`.
- Message routing for WebRTC signaling messages by peer ID.
- Manual testing support via `wscat` and documented flows in README.
- Makefile targets: `install`, `lint`, `test`, `run`.
- Unit tests for signaling domain and rooms service.
- Integration tests for WebSocket handler with `httptest` + `gorilla/websocket`.

### Notes
- This is an MVP: in-memory state, no auth, no persistence, single process.

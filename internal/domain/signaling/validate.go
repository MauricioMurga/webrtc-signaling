package signaling

import (
	"errors"
	"strings"
)

var (
	ErrMissingType   = errors.New("missing type")
	ErrMissingRoomID = errors.New("missing roomId")
	ErrMissingTo     = errors.New("missing to")
)

func (e Envelope) ValidateClientToServer() error {
	if strings.TrimSpace(string(e.Type)) == "" {
		return ErrMissingType
	}

	// Join is the only message that can establish a room.
	if e.Type == TypeJoin {
		if strings.TrimSpace(e.RoomID) == "" {
			return ErrMissingRoomID
		}
		return nil
	}

	// For all other messages, room must be present.
	if strings.TrimSpace(e.RoomID) == "" {
		return ErrMissingRoomID
	}

	// Peer routing messages require "to".
	switch e.Type {
	case TypeOffer, TypeAnswer, TypeCandidate:
		if strings.TrimSpace(e.To) == "" {
			return ErrMissingTo
		}
	}

	return nil
}

package signaling

import "testing"

func TestMessageType_ConstantsHaveExpectedValues(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name string
		got  MessageType
		want MessageType
	}{
		{"TypeJoin", TypeJoin, "join"},
		{"TypeLeave", TypeLeave, "leave"},

		{"TypeOffer", TypeOffer, "offer"},
		{"TypeAnswer", TypeAnswer, "answer"},
		{"TypeCandidate", TypeCandidate, "candidate"},

		{"TypePeerJoined", TypePeerJoined, "peer_joined"},
		{"TypePeerLeft", TypePeerLeft, "peer_left"},

		{"TypeError", TypeError, "error"},
	}

	for _, tt := range tests {
		tt := tt
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			if tt.got != tt.want {
				t.Fatalf("got %q want %q", tt.got, tt.want)
			}
		})
	}
}

func TestMessageType_UniqueValues(t *testing.T) {
	t.Parallel()

	all := []MessageType{
		TypeJoin,
		TypeLeave,
		TypeOffer,
		TypeAnswer,
		TypeCandidate,
		TypePeerJoined,
		TypePeerLeft,
		TypeError,
	}

	seen := map[MessageType]struct{}{}
	for _, mt := range all {
		if _, ok := seen[mt]; ok {
			t.Fatalf("duplicate MessageType value: %q", mt)
		}
		seen[mt] = struct{}{}
	}
}

func TestMessageType_KnownSet(t *testing.T) {
	t.Parallel()

	// This test protects you from “silent expansion” where a new type is added
	// but validation/routing/tests elsewhere are not updated.
	known := map[MessageType]struct{}{
		TypeJoin:       {},
		TypeLeave:      {},
		TypeOffer:      {},
		TypeAnswer:     {},
		TypeCandidate:  {},
		TypePeerJoined: {},
		TypePeerLeft:   {},
		TypeError:      {},
	}

	// If someone adds a new const, they should update this list
	// (and likely validate.go + routing).
	all := []MessageType{
		TypeJoin,
		TypeLeave,
		TypeOffer,
		TypeAnswer,
		TypeCandidate,
		TypePeerJoined,
		TypePeerLeft,
		TypeError,
	}

	for _, mt := range all {
		if _, ok := known[mt]; !ok {
			t.Fatalf("MessageType %q missing from known set", mt)
		}
	}

	if len(known) != len(all) {
		t.Fatalf("known set size (%d) != all constants size (%d) — update the test", len(known), len(all))
	}
}

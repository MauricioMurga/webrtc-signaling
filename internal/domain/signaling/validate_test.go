package signaling

import "testing"

func TestEnvelope_ValidateClientToServer(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name string
		in   Envelope
		want error
	}{
		{
			name: "missing type",
			in:   Envelope{},
			want: ErrMissingType,
		},
		{
			name: "type is whitespace only",
			in:   Envelope{Type: MessageType("   ")},
			want: ErrMissingType,
		},

		// join rules
		{
			name: "join missing roomId",
			in:   Envelope{Type: TypeJoin},
			want: ErrMissingRoomID,
		},
		{
			name: "join roomId whitespace only",
			in:   Envelope{Type: TypeJoin, RoomID: "   "},
			want: ErrMissingRoomID,
		},
		{
			name: "join ok (roomId present)",
			in:   Envelope{Type: TypeJoin, RoomID: "room-1"},
			want: nil,
		},

		// non-join requires roomId
		{
			name: "leave missing roomId",
			in:   Envelope{Type: TypeLeave},
			want: ErrMissingRoomID,
		},
		{
			name: "unknown type still requires roomId (non-join path)",
			in:   Envelope{Type: MessageType("whatever")},
			want: ErrMissingRoomID,
		},
		{
			name: "unknown type with roomId ok (no 'to' requirement)",
			in:   Envelope{Type: MessageType("whatever"), RoomID: "room-1"},
			want: nil,
		},

		// routing messages require "to"
		{
			name: "offer missing to",
			in:   Envelope{Type: TypeOffer, RoomID: "room-1"},
			want: ErrMissingTo,
		},
		{
			name: "offer to whitespace only",
			in:   Envelope{Type: TypeOffer, RoomID: "room-1", To: "   "},
			want: ErrMissingTo,
		},
		{
			name: "offer ok",
			in:   Envelope{Type: TypeOffer, RoomID: "room-1", To: "bob"},
			want: nil,
		},

		{
			name: "answer missing to",
			in:   Envelope{Type: TypeAnswer, RoomID: "room-1"},
			want: ErrMissingTo,
		},
		{
			name: "answer ok",
			in:   Envelope{Type: TypeAnswer, RoomID: "room-1", To: "bob"},
			want: nil,
		},

		{
			name: "candidate missing to",
			in:   Envelope{Type: TypeCandidate, RoomID: "room-1"},
			want: ErrMissingTo,
		},
		{
			name: "candidate ok",
			in:   Envelope{Type: TypeCandidate, RoomID: "room-1", To: "bob"},
			want: nil,
		},

		// non-routing messages do not require "to"
		{
			name: "peer_joined ok without to",
			in:   Envelope{Type: TypePeerJoined, RoomID: "room-1"},
			want: nil,
		},
		{
			name: "error ok without to",
			in:   Envelope{Type: TypeError, RoomID: "room-1"},
			want: nil,
		},
	}

	for _, tt := range tests {
		tt := tt
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			err := tt.in.ValidateClientToServer()
			if err != tt.want {
				t.Fatalf("got err=%v want=%v", err, tt.want)
			}
		})
	}
}

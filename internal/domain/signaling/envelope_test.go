package signaling

import (
	"bytes"
	"encoding/json"
	"testing"
)

func mustRawJSON(t *testing.T, v any) *json.RawMessage {
	t.Helper()

	b, err := json.Marshal(v)
	if err != nil {
		t.Fatalf("json.Marshal: %v", err)
	}
	rm := json.RawMessage(b)
	return &rm
}

func TestEnvelope_JSONRoundTrip_WithData(t *testing.T) {
	t.Parallel()

	orig := Envelope{
		Type:   MessageType("offer"),
		RoomID: "room-123",
		From:   "alice",
		To:     "bob",
		ReqID:  "req-1",
		Data:   mustRawJSON(t, map[string]any{"sdp": "v=0", "type": "offer"}),
	}

	b, err := json.Marshal(orig)
	if err != nil {
		t.Fatalf("Marshal: %v", err)
	}

	// Make sure "data" is embedded as JSON object, not as a quoted string.
	if bytes.Contains(b, []byte(`"data":"`)) {
		t.Fatalf("data looks double-encoded, got: %s", string(b))
	}
	if !bytes.Contains(b, []byte(`"data":{`)) {
		t.Fatalf("expected data as JSON object, got: %s", string(b))
	}

	var decoded Envelope
	if err := json.Unmarshal(b, &decoded); err != nil {
		t.Fatalf("Unmarshal: %v", err)
	}

	if decoded.Type != orig.Type {
		t.Fatalf("Type: got %q want %q", decoded.Type, orig.Type)
	}
	if decoded.RoomID != orig.RoomID {
		t.Fatalf("RoomID: got %q want %q", decoded.RoomID, orig.RoomID)
	}
	if decoded.From != orig.From {
		t.Fatalf("From: got %q want %q", decoded.From, orig.From)
	}
	if decoded.To != orig.To {
		t.Fatalf("To: got %q want %q", decoded.To, orig.To)
	}
	if decoded.ReqID != orig.ReqID {
		t.Fatalf("ReqID: got %q want %q", decoded.ReqID, orig.ReqID)
	}

	if decoded.Data == nil || orig.Data == nil {
		t.Fatalf("Data: expected non-nil")
	}

	// Compare the raw JSON bytes (whitespace-insensitive).
	var gotAny, wantAny any
	if err := json.Unmarshal(*decoded.Data, &gotAny); err != nil {
		t.Fatalf("Unmarshal decoded.Data: %v", err)
	}
	if err := json.Unmarshal(*orig.Data, &wantAny); err != nil {
		t.Fatalf("Unmarshal orig.Data: %v", err)
	}

	gotNorm, _ := json.Marshal(gotAny)
	wantNorm, _ := json.Marshal(wantAny)

	if !bytes.Equal(gotNorm, wantNorm) {
		t.Fatalf("Data mismatch:\n got:  %s\n want: %s", gotNorm, wantNorm)
	}
}

func TestEnvelope_JSON_Omitempty(t *testing.T) {
	t.Parallel()

	env := Envelope{
		Type: MessageType("join"),
		// Everything else is zero value / nil
	}

	b, err := json.Marshal(env)
	if err != nil {
		t.Fatalf("Marshal: %v", err)
	}

	// Should contain type
	if !bytes.Contains(b, []byte(`"type":"join"`)) {
		t.Fatalf("expected type field, got: %s", string(b))
	}

	// Should NOT contain omitempty fields
	for _, key := range []string{`roomId`, `from`, `to`, `data`, `reqId`} {
		if bytes.Contains(b, []byte(`"`+key+`"`)) {
			t.Fatalf("did not expect %q field, got: %s", key, string(b))
		}
	}
}

func TestEnvelope_JSON_DataCanBeArrayOrString(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name string
		data any
		want string // substring we expect in the marshaled JSON
	}{
		{
			name: "array",
			data: []any{1, 2, 3},
			want: `"data":[1,2,3]`,
		},
		{
			name: "string",
			data: "hello",
			want: `"data":"hello"`,
		},
	}

	for _, tt := range tests {
		tt := tt
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			env := Envelope{
				Type: MessageType("event"),
				Data: mustRawJSON(t, tt.data),
			}

			b, err := json.Marshal(env)
			if err != nil {
				t.Fatalf("Marshal: %v", err)
			}

			if !bytes.Contains(b, []byte(tt.want)) {
				t.Fatalf("expected %q in JSON, got: %s", tt.want, string(b))
			}

			var decoded Envelope
			if err := json.Unmarshal(b, &decoded); err != nil {
				t.Fatalf("Unmarshal: %v", err)
			}
			if decoded.Data == nil {
				t.Fatalf("expected Data non-nil")
			}
		})
	}
}

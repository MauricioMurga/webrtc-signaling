package rooms

import (
	"io"
	"log/slog"
	"sync"
	"testing"
)

func testLogger() *slog.Logger {
	// Discard logs in tests; we’re testing behavior, not output.
	return slog.New(slog.NewTextHandler(io.Discard, &slog.HandlerOptions{}))
}

func TestManager_GetOrCreate_CreatesAndReuses(t *testing.T) {
	t.Parallel()

	m := NewManager(testLogger())

	r1 := m.GetOrCreate("room-1")
	if r1 == nil {
		t.Fatalf("expected non-nil room")
	}
	if r1.ID != "room-1" {
		t.Fatalf("room ID got %q want %q", r1.ID, "room-1")
	}

	// Same room should be returned (same pointer)
	r2 := m.GetOrCreate("room-1")
	if r2 != r1 {
		t.Fatalf("expected same room pointer on second GetOrCreate")
	}

	// Different room should be different pointer
	r3 := m.GetOrCreate("room-2")
	if r3 == nil {
		t.Fatalf("expected non-nil room")
	}
	if r3.ID != "room-2" {
		t.Fatalf("room ID got %q want %q", r3.ID, "room-2")
	}
	if r3 == r1 {
		t.Fatalf("expected different room pointers for different IDs")
	}
}

func TestManager_Get(t *testing.T) {
	t.Parallel()

	m := NewManager(testLogger())

	if _, ok := m.Get("missing"); ok {
		t.Fatalf("expected missing room to not be found")
	}

	created := m.GetOrCreate("room-1")
	got, ok := m.Get("room-1")
	if !ok {
		t.Fatalf("expected room-1 to be found")
	}
	if got != created {
		t.Fatalf("expected Get to return same pointer as created")
	}
}

func TestManager_RemoveIfEmpty(t *testing.T) {
	t.Parallel()

	m := NewManager(testLogger())

	// Not present is a no-op
	m.RemoveIfEmpty("missing")

	// Create room and confirm present
	r := m.GetOrCreate("room-1")
	if _, ok := m.Get("room-1"); !ok {
		t.Fatalf("expected room-1 present after create")
	}

	// If room has a peer, it should NOT be removed
	r.AddPeer(&Peer{ID: "alice"})
	m.RemoveIfEmpty("room-1")
	if _, ok := m.Get("room-1"); !ok {
		t.Fatalf("expected room-1 to remain when non-empty")
	}

	// Remove peer, then removal should succeed
	r.RemovePeer("alice")
	m.RemoveIfEmpty("room-1")
	if _, ok := m.Get("room-1"); ok {
		t.Fatalf("expected room-1 to be removed when empty")
	}
}

func TestManager_ConcurrentGetOrCreate(t *testing.T) {
	t.Parallel()

	// This is mainly to be run with: go test -race ./...
	// Verifies our locking prevents concurrent map writes and returns a consistent room.
	m := NewManager(testLogger())

	const goroutines = 50
	var wg sync.WaitGroup
	wg.Add(goroutines)

	rooms := make([]*Room, goroutines)
	for i := 0; i < goroutines; i++ {
		i := i
		go func() {
			defer wg.Done()
			rooms[i] = m.GetOrCreate("room-1")
		}()
	}
	wg.Wait()

	first := rooms[0]
	if first == nil {
		t.Fatalf("expected non-nil room")
	}
	for i, r := range rooms {
		if r != first {
			t.Fatalf("expected all goroutines to receive same room pointer; idx %d differed", i)
		}
	}
}

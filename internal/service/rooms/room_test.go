package rooms

import (
	"reflect"
	"sort"
	"sync"
	"testing"
)

func TestRoom_AddGetRemovePeer(t *testing.T) {
	t.Parallel()

	r := NewRoom("room-1")

	if !r.IsEmpty() {
		t.Fatalf("expected room to be empty initially")
	}

	p := &Peer{ID: "alice"}
	r.AddPeer(p)

	if r.IsEmpty() {
		t.Fatalf("expected room to be non-empty after AddPeer")
	}

	got, ok := r.GetPeer("alice")
	if !ok {
		t.Fatalf("expected to find peer alice")
	}
	if got != p {
		t.Fatalf("expected same peer pointer back")
	}

	r.RemovePeer("alice")
	if _, ok := r.GetPeer("alice"); ok {
		t.Fatalf("expected alice to be removed")
	}
	if !r.IsEmpty() {
		t.Fatalf("expected room to be empty after removal")
	}
}

func TestRoom_RemovePeer_NonExistingIsNoop(t *testing.T) {
	t.Parallel()

	r := NewRoom("room-1")
	r.RemovePeer("nope") // should not panic

	if !r.IsEmpty() {
		t.Fatalf("expected room to stay empty")
	}
}

func TestRoom_PeerIDs_Except(t *testing.T) {
	t.Parallel()

	r := NewRoom("room-1")
	r.AddPeer(&Peer{ID: "alice"})
	r.AddPeer(&Peer{ID: "bob"})
	r.AddPeer(&Peer{ID: "carol"})

	got := r.PeerIDs("bob")
	sort.Strings(got)

	want := []string{"alice", "carol"}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("PeerIDs(except=bob) got %v want %v", got, want)
	}

	got2 := r.PeerIDs("")
	sort.Strings(got2)

	want2 := []string{"alice", "bob", "carol"}
	if !reflect.DeepEqual(got2, want2) {
		t.Fatalf("PeerIDs(except=\"\") got %v want %v", got2, want2)
	}

	got3 := r.PeerIDs("not-present")
	sort.Strings(got3)
	if !reflect.DeepEqual(got3, want2) {
		t.Fatalf("PeerIDs(except=not-present) got %v want %v", got3, want2)
	}
}

func TestRoom_ConcurrentAddRemoveGet(t *testing.T) {
	t.Parallel()

	// This test is mainly to be run with: go test -race ./...
	// It ensures our locking is correct under concurrency.
	r := NewRoom("room-1")

	const n = 200
	var wg sync.WaitGroup
	wg.Add(3)

	go func() {
		defer wg.Done()
		for i := 0; i < n; i++ {
			r.AddPeer(&Peer{ID: idFor(i)})
		}
	}()

	go func() {
		defer wg.Done()
		for i := 0; i < n; i++ {
			// Mix gets while writes are happening
			_, _ = r.GetPeer(idFor(i))
		}
	}()

	go func() {
		defer wg.Done()
		for i := 0; i < n; i++ {
			r.RemovePeer(idFor(i))
		}
	}()

	wg.Wait()
	// Can't assert empty deterministically because add/remove interleave,
	// but we can at least ensure it doesn't panic / race.
}

func idFor(i int) string {
	// tiny helper to avoid fmt in a hot loop
	const letters = "abcdefghijklmnopqrstuvwxyz"
	b := []byte{'p', 'e', 'e', 'r', '-', letters[i%len(letters)], byte('0' + (i/len(letters))%10)}
	return string(b)
}

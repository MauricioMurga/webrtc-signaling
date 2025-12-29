package rooms

import (
	"bytes"
	"errors"
	"sync"
	"sync/atomic"
	"testing"
	"time"
)

func TestNewPeer_SetsFields(t *testing.T) {
	t.Parallel()

	var called atomic.Bool
	send := func(_ []byte) error {
		called.Store(true)
		return nil
	}

	p := NewPeer("alice", send)
	if p.ID != "alice" {
		t.Fatalf("ID got %q want %q", p.ID, "alice")
	}

	if err := p.Send([]byte("hi")); err != nil {
		t.Fatalf("Send returned error: %v", err)
	}
	if !called.Load() {
		t.Fatalf("expected send callback to be called")
	}
}

func TestPeer_Send_PassesPayloadThrough(t *testing.T) {
	t.Parallel()

	want := []byte(`{"x":1}`)
	var got []byte

	p := NewPeer("alice", func(b []byte) error {
		got = append([]byte(nil), b...) // copy
		return nil
	})

	if err := p.Send(want); err != nil {
		t.Fatalf("Send returned error: %v", err)
	}

	if !bytes.Equal(got, want) {
		t.Fatalf("payload mismatch got=%q want=%q", got, want)
	}
}

func TestPeer_Send_PropagatesError(t *testing.T) {
	t.Parallel()

	wantErr := errors.New("write failed")

	p := NewPeer("alice", func(_ []byte) error {
		return wantErr
	})

	err := p.Send([]byte("x"))
	if err == nil {
		t.Fatalf("expected error, got nil")
	}
	if !errors.Is(err, wantErr) {
		t.Fatalf("expected errors.Is(err, wantErr) true; err=%v", err)
	}
}

func TestPeer_Send_IsSerialized(t *testing.T) {
	t.Parallel()

	// We want to detect if send() is ever called concurrently.
	// If the mutex works, concurrentInSend should never exceed 1.
	var concurrentInSend int32
	var maxConcurrent int32

	// Block the first sender until we allow it to proceed,
	// so other goroutines try to enter Send() while it's running.
	started := make(chan struct{})
	release := make(chan struct{})

	p := NewPeer("alice", func(_ []byte) error {
		cur := atomic.AddInt32(&concurrentInSend, 1)
		// track max
		for {
			prev := atomic.LoadInt32(&maxConcurrent)
			if cur <= prev || atomic.CompareAndSwapInt32(&maxConcurrent, prev, cur) {
				break
			}
		}

		select {
		case <-started:
			// already closed
		default:
			close(started) // signal first entry
		}

		<-release // hold until test releases
		atomic.AddInt32(&concurrentInSend, -1)
		return nil
	})

	// Kick one send that will block inside send()
	var wg sync.WaitGroup
	wg.Add(1)
	go func() {
		defer wg.Done()
		_ = p.Send([]byte("first"))
	}()

	<-started // ensure first send is inside callback

	// Try many concurrent Send calls; if Send isn't serialized,
	// the callback would run concurrently and maxConcurrent would increase.
	const n = 25
	wg.Add(n)
	for i := 0; i < n; i++ {
		go func() {
			defer wg.Done()
			_ = p.Send([]byte("x"))
		}()
	}

	// Give goroutines a moment to contend on the mutex.
	time.Sleep(25 * time.Millisecond)
	close(release)
	wg.Wait()

	if atomic.LoadInt32(&maxConcurrent) != 1 {
		t.Fatalf("expected send callback to be serialized; maxConcurrent=%d", maxConcurrent)
	}
}

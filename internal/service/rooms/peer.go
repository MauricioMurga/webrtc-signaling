package rooms

import (
	"sync"
)

type Peer struct {
	ID string

	mu   sync.Mutex
	send func([]byte) error // transport callback (WS write)
}

func NewPeer(id string, send func([]byte) error) *Peer {
	return &Peer{ID: id, send: send}
}

func (p *Peer) Send(payload []byte) error {
	p.mu.Lock()
	defer p.mu.Unlock()
	return p.send(payload)
}

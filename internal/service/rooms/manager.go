package rooms

import (
	"errors"
	"log/slog"
	"sync"
)

var ErrRoomNotFound = errors.New("room not found")

type Manager struct {
	log *slog.Logger

	mu    sync.RWMutex
	rooms map[string]*Room
}

func NewManager(log *slog.Logger) *Manager {
	return &Manager{
		log:   log,
		rooms: make(map[string]*Room),
	}
}

func (m *Manager) GetOrCreate(roomID string) *Room {
	m.mu.Lock()
	defer m.mu.Unlock()

	if r, ok := m.rooms[roomID]; ok {
		return r
	}

	r := NewRoom(roomID)
	m.rooms[roomID] = r
	m.log.Info("room created", "roomId", roomID)
	return r
}

func (m *Manager) Get(roomID string) (*Room, bool) {
	m.mu.RLock()
	defer m.mu.RUnlock()
	r, ok := m.rooms[roomID]
	return r, ok
}

func (m *Manager) RemoveIfEmpty(roomID string) {
	m.mu.Lock()
	defer m.mu.Unlock()

	r, ok := m.rooms[roomID]
	if !ok {
		return
	}
	if r.IsEmpty() {
		delete(m.rooms, roomID)
		m.log.Info("room removed", "roomId", roomID)
	}
}

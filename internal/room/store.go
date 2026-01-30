package room

import "errors"

type Store interface {
	Save(room *Room) error
	Find(code string) (*Room, error)
}

type MemoryStore struct {
	rooms map[string]*Room
}

func NewMemoryStore() *MemoryStore {
	return &MemoryStore{
		rooms: make(map[string]*Room),
	}
}

func (store *MemoryStore) Save(room *Room) error {
	store.rooms[room.Code] = room
	return nil
}

func (store *MemoryStore) Find(code string) (*Room, error) {
	room, exists := store.rooms[code]
	if !exists {
		return nil, errors.New("room not found")
	}
	return room, nil
}

package room

import (
	"errors"
	"strconv"
)

type Store interface {
	Save(room *Room) error
	Find(code string) (*Room, error)
	NextCode() string
}

type MemoryStore struct {
	counter int
	rooms   map[string]*Room
}

func NewMemoryStore() *MemoryStore {
	return &MemoryStore{
		counter: 0,
		rooms:   make(map[string]*Room),
	}
}

func (store *MemoryStore) NextCode() string {
	store.counter++
	return strconv.Itoa(store.counter)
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

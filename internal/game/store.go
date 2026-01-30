package game

import "errors"

type Store interface {
	Save(game *Game) error
	Find(code string) (*Game, error)
}

type MemoryStore struct {
	games map[string]*Game
}

func NewMemoryStore() *MemoryStore {
	return &MemoryStore{games: make(map[string]*Game)}
}

func (store *MemoryStore) Save(game *Game) error {
	if game.Code == "" {
		return errors.New("game code required")
	}
	store.games[game.Code] = game
	return nil
}

func (store *MemoryStore) Find(code string) (*Game, error) {
	game, exists := store.games[code]
	if !exists {
		return nil, errors.New("game not found")
	}
	return game, nil
}

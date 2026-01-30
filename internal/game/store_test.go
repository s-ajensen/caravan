package game

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestMemoryStore_SaveStoresGame(t *testing.T) {
	store := NewMemoryStore()
	game := &Game{Code: "ABC"}

	err := store.Save(game)

	assert.NoError(t, err)
}

func TestMemoryStore_SaveRequiresCode(t *testing.T) {
	store := NewMemoryStore()
	game := &Game{}

	err := store.Save(game)

	assert.Error(t, err)
}

func TestMemoryStore_FindRetrievesStoredGame(t *testing.T) {
	store := NewMemoryStore()
	game := &Game{Code: "ABC"}
	store.Save(game)

	found, err := store.Find("ABC")

	assert.NoError(t, err)
	assert.Equal(t, game, found)
}

func TestMemoryStore_FindReturnsErrorForUnknownCode(t *testing.T) {
	store := NewMemoryStore()

	_, err := store.Find("nonexistent")

	assert.Error(t, err)
}

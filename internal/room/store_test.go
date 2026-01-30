package room

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestMemoryStore_NextCodeReturnsUniqueCodes(t *testing.T) {
	store := NewMemoryStore()

	firstCode := store.NextCode()
	secondCode := store.NextCode()

	assert.NotEmpty(t, firstCode)
	assert.NotEmpty(t, secondCode)
	assert.NotEqual(t, firstCode, secondCode)
}

func TestMemoryStore_SaveStoresRoom(t *testing.T) {
	store := NewMemoryStore()
	room := &Room{Code: "ABC"}

	err := store.Save(room)

	assert.NoError(t, err)
}

func TestMemoryStore_FindRetrievesStoredRoom(t *testing.T) {
	store := NewMemoryStore()
	room := &Room{Code: "ABC"}
	store.Save(room)

	found, err := store.Find("ABC")

	assert.NoError(t, err)
	assert.Equal(t, room, found)
}

func TestMemoryStore_FindReturnsErrorForUnknownCode(t *testing.T) {
	store := NewMemoryStore()

	_, err := store.Find("nonexistent")

	assert.Error(t, err)
}

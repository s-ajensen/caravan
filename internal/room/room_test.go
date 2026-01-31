package room

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestRoom_AddMemberAppendsMember(t *testing.T) {
	room := &Room{Code: "ABC"}

	room.AddMember("player-1")

	assert.Len(t, room.Members, 1)
	assert.Equal(t, "player-1", room.Members[0].PlayerID)
}

func TestRoom_CreatorAndOpponentReturnPlayerIDs(t *testing.T) {
	room := &Room{Code: "ABC"}
	room.AddMember("player-creator")
	room.AddMember("player-opponent")

	assert.Equal(t, "player-creator", room.Creator())
	assert.Equal(t, "player-opponent", room.Opponent())
}

func TestRoom_AccessorsReturnEmptyWhenMemberMissing(t *testing.T) {
	room := &Room{Code: "ABC"}
	assert.Empty(t, room.Creator())
	assert.Empty(t, room.Opponent())

	room.AddMember("player-creator")
	assert.Empty(t, room.Opponent())
}

func TestRoom_NewRoomIsWaitingForOpponent(t *testing.T) {
	room := &Room{Code: "ABC"}

	assert.Equal(t, StateWaitingForOpponent, room.State)
}

func TestRoom_MarkReadySetsPlayerReady(t *testing.T) {
	room := &Room{Code: "ABC"}
	room.AddMember("player-1")

	room.MarkReady("player-1")

	assert.True(t, room.Members[0].Ready)
}

func TestRoom_RemoveMember_RemovesPlayerFromRoom(t *testing.T) {
	room := &Room{Code: "ABC"}
	room.AddMember("creator-id")
	room.AddMember("opponent-id")

	room.RemoveMember("opponent-id")

	assert.Nil(t, room.FindMemberByPlayerID("opponent-id"))
}

func TestRoom_WhenCreatorLeaves_RemainingMemberBecomesCreator(t *testing.T) {
	room := &Room{Code: "ABC"}
	room.AddMember("alice")
	room.AddMember("bob")

	room.RemoveMember("alice")

	assert.Equal(t, "bob", room.Creator())
	assert.Empty(t, room.Opponent())
}

package room

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestRoom_AddMemberAppendsMember(t *testing.T) {
	room := &Room{Code: "ABC"}

	room.AddMember("player-1", RoleCreator)

	assert.Len(t, room.Members, 1)
	assert.Equal(t, "player-1", room.Members[0].PlayerID)
	assert.Equal(t, RoleCreator, room.Members[0].Role)
}

func TestRoom_CreatorAndOpponentReturnPlayerIDs(t *testing.T) {
	room := &Room{Code: "ABC"}
	room.AddMember("player-creator", RoleCreator)
	room.AddMember("player-opponent", RoleOpponent)

	assert.Equal(t, "player-creator", room.Creator())
	assert.Equal(t, "player-opponent", room.Opponent())
}

func TestRoom_AccessorsReturnEmptyWhenMemberMissing(t *testing.T) {
	room := &Room{Code: "ABC"}
	assert.Empty(t, room.Creator())
	assert.Empty(t, room.Opponent())

	room.AddMember("player-creator", RoleCreator)
	assert.Empty(t, room.Opponent())
}

func TestRoom_NewRoomIsWaitingForOpponent(t *testing.T) {
	room := &Room{Code: "ABC"}

	assert.Equal(t, StateWaitingForOpponent, room.State)
}

func TestRoom_MarkReadySetsPlayerReady(t *testing.T) {
	room := &Room{Code: "ABC"}
	room.AddMember("player-1", RoleCreator)

	room.MarkReady("player-1")

	assert.True(t, room.Members[0].Ready)
}

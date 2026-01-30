package room

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func newTestService() *Service {
	return NewService(NewMemoryStore())
}

func createRoomWithTwoPlayers(service *Service) string {
	code, _ := service.Create("player-alice")
	service.Join(code, "player-bob")
	return code
}

func validDeck() []int {
	return make([]int, MinDeckSize)
}

func TestService_CreateReturnsCodeAndRoomWithCreator(t *testing.T) {
	service := newTestService()

	code, room := service.Create("player-alice")

	assert.NotEmpty(t, code)
	assert.Equal(t, code, room.Code)
	assert.Equal(t, "player-alice", room.Creator())
}

func TestService_JoinReturnsRoomWithOpponent(t *testing.T) {
	service := newTestService()
	code, _ := service.Create("player-alice")

	room, err := service.Join(code, "player-bob")

	assert.NoError(t, err)
	assert.Equal(t, "player-alice", room.Creator())
	assert.Equal(t, "player-bob", room.Opponent())
	assert.Equal(t, StateWaitingForReady, room.State)
}

func TestService_OperationsReturnErrorForUnknownCode(t *testing.T) {
	service := newTestService()

	_, joinErr := service.Join("nonexistent", "player-bob")
	_, readyErr := service.MarkReady("nonexistent", "player-alice")

	assert.Error(t, joinErr)
	assert.Error(t, readyErr)
}

func TestService_MarkReadySetsPlayerReady(t *testing.T) {
	service := newTestService()
	code, _ := service.Create("player-alice")
	service.SetDeck(code, "player-alice", validDeck())

	room, err := service.MarkReady(code, "player-alice")

	assert.NoError(t, err)
	assert.True(t, room.Members[0].Ready)
}

func TestService_BothReadyTransitionsToPlaying(t *testing.T) {
	service := newTestService()
	code := createRoomWithTwoPlayers(service)
	service.SetDeck(code, "player-alice", validDeck())
	service.SetDeck(code, "player-bob", validDeck())

	service.MarkReady(code, "player-alice")
	room, _ := service.MarkReady(code, "player-bob")

	assert.Equal(t, StatePlaying, room.State)
	assert.Len(t, room.Members[0].Hand, 8)
	assert.Len(t, room.Members[1].Hand, 8)
}

func TestService_MarkReadyRequiresDeck(t *testing.T) {
	service := newTestService()
	code := createRoomWithTwoPlayers(service)

	_, err := service.MarkReady(code, "player-alice")

	assert.Error(t, err)
}

func TestService_SetDeckRejectsFewerThan30Cards(t *testing.T) {
	service := newTestService()
	code, _ := service.Create("player-alice")
	tooFewCards := make([]int, 10)

	_, err := service.SetDeck(code, "player-alice", tooFewCards)

	assert.Error(t, err)
}

func TestService_SetDeckRejectsInvalidCardIDs(t *testing.T) {
	service := newTestService()
	code, _ := service.Create("player-alice")
	deckWithInvalidCard := make([]int, 30)
	deckWithInvalidCard[0] = 100

	_, err := service.SetDeck(code, "player-alice", deckWithInvalidCard)

	assert.Error(t, err)
}

func TestService_SetDeckStoresCardsOnMember(t *testing.T) {
	service := newTestService()
	code, _ := service.Create("player-alice")
	cards := validDeck()
	cards[0] = 7
	cards[1] = 13

	room, _ := service.SetDeck(code, "player-alice", cards)

	member := room.Members[0]
	assert.Equal(t, cards, member.Deck)
}

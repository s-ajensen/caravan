package match

import (
	"caravan/internal/game"
	"caravan/internal/room"
	"testing"

	"github.com/stretchr/testify/assert"
)

func newTestService() *Service {
	return NewService(room.NewMemoryStore(), game.NewMemoryStore())
}

func createRoomWithTwoPlayers(service *Service) string {
	code, _ := service.Create("player-alice")
	service.Join(code, "player-bob")
	return code
}

func validDeck() []int {
	return make([]int, game.MinDeckSize)
}

func TestService_CreateReturnsCodeAndRoomWithCreator(t *testing.T) {
	service := newTestService()

	code, rm := service.Create("player-alice")

	assert.NotEmpty(t, code)
	assert.Equal(t, code, rm.Code)
	assert.Equal(t, "player-alice", rm.Creator())
}

func TestService_JoinReturnsRoomWithOpponent(t *testing.T) {
	service := newTestService()
	code, _ := service.Create("player-alice")

	rm, err := service.Join(code, "player-bob")

	assert.NoError(t, err)
	assert.Equal(t, "player-alice", rm.Creator())
	assert.Equal(t, "player-bob", rm.Opponent())
	assert.Equal(t, room.StateWaitingForReady, rm.State)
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

	rm, err := service.MarkReady(code, "player-alice")

	assert.NoError(t, err)
	assert.True(t, rm.Members[0].Ready)
}

func TestService_BothReadyTransitionsToPlaying(t *testing.T) {
	service := newTestService()
	code := createRoomWithTwoPlayers(service)
	service.SetDeck(code, "player-alice", validDeck())
	service.SetDeck(code, "player-bob", validDeck())

	service.MarkReady(code, "player-alice")
	rm, _ := service.MarkReady(code, "player-bob")

	assert.Equal(t, room.StatePlaying, rm.State)
	assert.Len(t, service.Game(code).FindPlayer("player-alice").Hand, 8)
	assert.Len(t, service.Game(code).FindPlayer("player-bob").Hand, 8)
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

func TestService_SetDeckStoresCardsOnGame(t *testing.T) {
	service := newTestService()
	code, _ := service.Create("player-alice")
	cards := validDeck()
	cards[0] = 7
	cards[1] = 13

	service.SetDeck(code, "player-alice", cards)

	player := service.Game(code).FindPlayer("player-alice")
	assert.Equal(t, cards, player.Deck)
}

func TestService_CreateReturnsValidCodeFormat(t *testing.T) {
	service := newTestService()

	code, _ := service.Create("player-alice")

	assert.Len(t, code, 4)
	assert.Regexp(t, "^[ABCDEFGHJKMNPQRSTUVWXYZ23456789]{4}$", code)
}

func TestService_CreateAvoidsCollisionWithExistingRoom(t *testing.T) {
	collidingCode := "AAAA"
	uniqueCode := "BBBB"
	callCount := 0
	codeGenerator := func() string {
		callCount++
		if callCount == 1 {
			return collidingCode
		}
		return uniqueCode
	}
	service := NewServiceWithCodeGenerator(room.NewMemoryStore(), game.NewMemoryStore(), codeGenerator)
	service.Create("player-existing")

	code, _ := service.Create("player-new")

	assert.Equal(t, uniqueCode, code)
}

type spyConn struct {
	messages [][]byte
}

func (conn *spyConn) WriteMessage(messageType int, data []byte) error {
	conn.messages = append(conn.messages, data)
	return nil
}

func (conn *spyConn) Close() error {
	return nil
}

func TestService_Join_BroadcastsToRoom(t *testing.T) {
	hub := NewHub()
	service := NewServiceWithHub(room.NewMemoryStore(), game.NewMemoryStore(), hub)
	code, _ := service.Create("player-alice")
	conn := &spyConn{}
	hub.Register(code, conn)

	service.Join(code, "player-bob")

	assert.Equal(t, 1, len(conn.messages))
}

func TestService_MarkReady_BroadcastsToRoom(t *testing.T) {
	hub := NewHub()
	service := NewServiceWithHub(room.NewMemoryStore(), game.NewMemoryStore(), hub)
	code, _ := service.Create("player-alice")
	service.Join(code, "player-bob")
	conn := &spyConn{}
	hub.Register(code, conn)
	service.SetDeck(code, "player-alice", validDeck())

	service.MarkReady(code, "player-alice")

	assert.Equal(t, 1, len(conn.messages))
}

func TestService_LeaveRemovesMemberFromRoom(t *testing.T) {
	service := newTestService()
	code := createRoomWithTwoPlayers(service)

	service.Leave(code, "player-bob")

	assert.False(t, service.IsMember(code, "player-bob"))
}

func TestService_LeaveRevertsStateWhenOpponentLeaves(t *testing.T) {
	service := newTestService()
	code := createRoomWithTwoPlayers(service)

	service.Leave(code, "player-bob")

	rm, _ := service.roomStore.Find(code)
	assert.Equal(t, room.StateWaitingForOpponent, rm.State)
}

func TestService_Leave_BroadcastsToRoom(t *testing.T) {
	hub := NewHub()
	service := NewServiceWithHub(room.NewMemoryStore(), game.NewMemoryStore(), hub)
	code, _ := service.Create("player-alice")
	service.Join(code, "player-bob")
	conn := &spyConn{}
	hub.Register(code, conn)

	service.Leave(code, "player-bob")

	assert.Equal(t, 1, len(conn.messages))
}

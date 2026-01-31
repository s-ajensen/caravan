package game

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func validDeck() []int {
	return make([]int, MinDeckSize)
}

func TestValidateDeck_RejectsFewerThan30Cards(t *testing.T) {
	tooFewCards := make([]int, 10)

	err := ValidateDeck(tooFewCards)

	assert.Error(t, err)
}

func TestValidateDeck_RejectsInvalidCardIDs(t *testing.T) {
	deckWithInvalidCard := make([]int, 30)
	deckWithInvalidCard[0] = 100

	err := ValidateDeck(deckWithInvalidCard)

	assert.Error(t, err)
}

func TestValidateDeck_AcceptsValidDeck(t *testing.T) {
	deck := validDeck()

	err := ValidateDeck(deck)

	assert.NoError(t, err)
}

func TestDealHands_DealsCardsToPlayers(t *testing.T) {
	deck1 := make([]int, MinDeckSize)
	deck2 := make([]int, MinDeckSize)
	for index := range deck1 {
		deck1[index] = index
		deck2[index] = index + 100
	}
	game := NewGame([]Player{
		{PlayerID: "player-alice", Deck: deck1},
		{PlayerID: "player-bob", Deck: deck2},
	})

	DealHands(game)

	assert.Len(t, game.Players[0].Hand, InitialHandSize)
	assert.Len(t, game.Players[1].Hand, InitialHandSize)
	assert.Len(t, game.Players[0].Deck, MinDeckSize-InitialHandSize)
	assert.Len(t, game.Players[1].Deck, MinDeckSize-InitialHandSize)
}

func TestNewGame_EachPlayerHasThreeCaravans(t *testing.T) {
	game := NewGame([]Player{
		{PlayerID: "player-alice", Deck: validDeck()},
		{PlayerID: "player-bob", Deck: validDeck()},
	})

	assert.Len(t, game.Players[0].Caravans, 3)
	assert.Len(t, game.Players[1].Caravans, 3)
}

func TestIsNumericCard_IdentifiesNumericAndNonNumericCards(t *testing.T) {
	assert.True(t, IsNumericCard(0), "Ace (card 0) should be numeric")
	assert.True(t, IsNumericCard(9), "10 (card 9) should be numeric")
	assert.False(t, IsNumericCard(10), "Jack (card 10) should NOT be numeric")
	assert.False(t, IsNumericCard(52), "Joker (card 52) should NOT be numeric")
}

func TestCardValue_ReturnsNumericValueForCards(t *testing.T) {
	assert.Equal(t, 1, CardValue(0), "Ace (card 0) should have value 1")
	assert.Equal(t, 2, CardValue(1), "2 (card 1) should have value 2")
	assert.Equal(t, 10, CardValue(9), "10 (card 9) should have value 10")
	assert.Equal(t, 1, CardValue(13), "Ace of second suit (card 13) should have value 1")
	assert.Equal(t, 10, CardValue(22), "10 of second suit (card 22) should have value 10")
}

func TestPlaceCard_AddsCardToCaravan(t *testing.T) {
	sevenOfSpades := 6
	eightOfSpades := 7
	nineOfSpades := 8
	game := NewGame([]Player{
		{PlayerID: "player-alice", Deck: validDeck(), Hand: []int{sevenOfSpades, eightOfSpades, nineOfSpades}},
	})

	game.PlaceCard("player-alice", sevenOfSpades, 0)

	assert.Contains(t, game.Players[0].Caravans[0].Cards, sevenOfSpades)
	assert.NotContains(t, game.Players[0].Hand, sevenOfSpades)
	assert.Contains(t, game.Players[0].Hand, eightOfSpades)
	assert.Contains(t, game.Players[0].Hand, nineOfSpades)
}

func TestCardName_ReturnsDisplayName(t *testing.T) {
	assert.Equal(t, "A♠", CardName(0))
	assert.Equal(t, "10♠", CardName(9))
	assert.Equal(t, "J♠", CardName(10))
	assert.Equal(t, "A♥", CardName(13))
	assert.Equal(t, "Joker", CardName(52))
}

package game

import "errors"

const (
	MinDeckSize     = 30
	MaxCardID       = 53
	InitialHandSize = 8
)

type Caravan struct {
	Cards []int
}

type Player struct {
	PlayerID string
	Deck     []int
	Hand     []int
	Caravans []Caravan
}

func (player *Player) removeFromHand(cardID int) {
	newHand := []int{}
	for _, handCardID := range player.Hand {
		if handCardID != cardID {
			newHand = append(newHand, handCardID)
		}
	}
	player.Hand = newHand
}

type Game struct {
	Code    string
	Players []Player
}

func IsNumericCard(cardID int) bool {
	rank := cardID % 13
	return cardID <= 51 && rank <= 9
}

func CardValue(cardID int) int {
	return cardID%13 + 1
}

func ValidateDeck(cards []int) error {
	if len(cards) < MinDeckSize {
		return errors.New("deck must have at least 30 cards")
	}
	for _, cardID := range cards {
		if cardID < 0 || cardID > MaxCardID {
			return errors.New("invalid card ID")
		}
	}
	return nil
}

func NewGame(players []Player) *Game {
	for index := range players {
		players[index].Caravans = make([]Caravan, 3)
	}
	return &Game{Players: players}
}

func DealHands(game *Game) {
	for index := range game.Players {
		game.Players[index].Hand = game.Players[index].Deck[:InitialHandSize]
		game.Players[index].Deck = game.Players[index].Deck[InitialHandSize:]
	}
}

func (game *Game) FindPlayer(playerID string) *Player {
	for index := range game.Players {
		if game.Players[index].PlayerID == playerID {
			return &game.Players[index]
		}
	}
	return nil
}

func (game *Game) SetDeck(playerID string, cards []int) {
	player := game.FindPlayer(playerID)
	if player != nil {
		player.Deck = cards
		return
	}
	game.Players = append(game.Players, Player{PlayerID: playerID, Deck: cards})
}

func (game *Game) PlaceCard(playerID string, cardID int, caravanIndex int) {
	player := game.FindPlayer(playerID)
	player.Caravans[caravanIndex].Cards = append(player.Caravans[caravanIndex].Cards, cardID)
	player.removeFromHand(cardID)
}

func CardName(cardID int) string {
	if cardID >= 52 {
		return "Joker"
	}
	ranks := []string{"A", "2", "3", "4", "5", "6", "7", "8", "9", "10", "J", "Q", "K"}
	suits := []string{"♠", "♥", "♣", "♦"}
	rank := cardID % 13
	suit := cardID / 13
	return ranks[rank] + suits[suit]
}

package room

import "errors"

const (
	MinDeckSize     = 30
	MaxCardID       = 53
	InitialHandSize = 8
)

type Service struct {
	store Store
}

func NewService(store Store) *Service {
	return &Service{store: store}
}

func dealHands(room *Room) {
	for index := range room.Members {
		room.Members[index].Hand = room.Members[index].Deck[:InitialHandSize]
		room.Members[index].Deck = room.Members[index].Deck[InitialHandSize:]
	}
}

func applyStateTransition(room *Room) {
	if room.AllReady() {
		room.State = StatePlaying
		dealHands(room)
		return
	}
	if room.HasOpponent() {
		room.State = StateWaitingForReady
	}
}

func validateDeck(cards []int) error {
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

func (service *Service) Create(playerID string) (string, *Room) {
	code := service.store.NextCode()
	room := &Room{Code: code, State: StateWaitingForOpponent}
	room.AddMember(playerID, RoleCreator)
	service.store.Save(room)
	return code, room
}

func (service *Service) Join(code string, playerID string) (*Room, error) {
	room, err := service.store.Find(code)
	if err != nil {
		return nil, err
	}
	room.AddMember(playerID, RoleOpponent)
	applyStateTransition(room)
	return room, nil
}

func (service *Service) MarkReady(code string, playerID string) (*Room, error) {
	room, err := service.store.Find(code)
	if err != nil {
		return nil, err
	}
	if !room.MemberHasDeck(playerID) {
		return nil, errors.New("player has no deck")
	}
	room.MarkReady(playerID)
	applyStateTransition(room)
	return room, nil
}

func (service *Service) SetDeck(code string, playerID string, cards []int) (*Room, error) {
	if err := validateDeck(cards); err != nil {
		return nil, err
	}
	room, err := service.store.Find(code)
	if err != nil {
		return nil, err
	}
	room.SetDeck(playerID, cards)
	return room, nil
}

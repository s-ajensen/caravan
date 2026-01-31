package match

import (
	"caravan/internal/game"
	"caravan/internal/room"
	"encoding/json"
	"errors"
	"math/rand"
)

type MemberInfo struct {
	Name  string `json:"name"`
	Ready bool   `json:"ready"`
}

type RoomStateMessage struct {
	Members []MemberInfo `json:"members"`
	State   string       `json:"state"`
}

func roomStateToString(state room.RoomState) string {
	switch state {
	case room.StateWaitingForOpponent:
		return "waiting_for_opponent"
	case room.StateWaitingForReady:
		return "waiting_for_ready"
	case room.StatePlaying:
		return "playing"
	}
	return "unknown"
}

func randomCode() string {
	chars := "ABCDEFGHJKMNPQRSTUVWXYZ23456789"
	code := make([]byte, 4)
	for index := range code {
		code[index] = chars[rand.Intn(len(chars))]
	}
	return string(code)
}

type Service struct {
	roomStore     room.Store
	gameStore     game.Store
	codeGenerator func() string
	hub           *Hub
}

func NewService(roomStore room.Store, gameStore game.Store) *Service {
	return &Service{roomStore: roomStore, gameStore: gameStore, codeGenerator: randomCode}
}

func NewServiceWithCodeGenerator(roomStore room.Store, gameStore game.Store, codeGenerator func() string) *Service {
	return &Service{roomStore: roomStore, gameStore: gameStore, codeGenerator: codeGenerator}
}

func NewServiceWithHub(roomStore room.Store, gameStore game.Store, hub *Hub) *Service {
	return &Service{roomStore: roomStore, gameStore: gameStore, codeGenerator: randomCode, hub: hub}
}

func (service *Service) broadcastRoomState(rm *room.Room) {
	if service.hub == nil {
		return
	}
	msg := RoomStateMessage{
		State: roomStateToString(rm.State),
	}
	for _, member := range rm.Members {
		msg.Members = append(msg.Members, MemberInfo{
			Name:  member.PlayerID,
			Ready: member.Ready,
		})
	}
	data, _ := json.Marshal(msg)
	service.hub.Broadcast(rm.Code, data)
}

func (service *Service) ensureGame(code string) *game.Game {
	existing, err := service.gameStore.Find(code)
	if err == nil {
		return existing
	}
	newGame := &game.Game{Code: code, Players: []game.Player{}}
	service.gameStore.Save(newGame)
	return newGame
}

func (service *Service) Game(code string) *game.Game {
	found, _ := service.gameStore.Find(code)
	return found
}

func (service *Service) applyStateTransition(rm *room.Room) {
	if rm.AllReady() {
		rm.State = room.StatePlaying
		gameInstance, _ := service.gameStore.Find(rm.Code)
		game.DealHands(gameInstance)
		return
	}
	if rm.HasOpponent() {
		rm.State = room.StateWaitingForReady
	}
}

func (service *Service) nextCode() string {
	for {
		code := service.codeGenerator()
		if _, err := service.roomStore.Find(code); err != nil {
			return code
		}
	}
}

func (service *Service) Create(playerID string) (string, *room.Room) {
	code := service.nextCode()
	rm := &room.Room{Code: code, State: room.StateWaitingForOpponent}
	rm.AddMember(playerID)
	service.roomStore.Save(rm)
	return code, rm
}

func (service *Service) Join(code string, playerID string) (*room.Room, error) {
	rm, err := service.roomStore.Find(code)
	if err != nil {
		return nil, err
	}
	rm.AddMember(playerID)
	service.applyStateTransition(rm)
	service.broadcastRoomState(rm)
	return rm, nil
}

func (service *Service) MarkReady(code string, playerID string) (*room.Room, error) {
	rm, err := service.roomStore.Find(code)
	if err != nil {
		return nil, err
	}
	if !rm.MemberHasDeck(playerID) {
		return nil, errors.New("player has no deck")
	}
	rm.MarkReady(playerID)
	service.applyStateTransition(rm)
	service.broadcastRoomState(rm)
	return rm, nil
}

func (service *Service) IsMember(code string, playerID string) bool {
	rm, err := service.roomStore.Find(code)
	if err != nil {
		return false
	}
	return rm.FindMemberByPlayerID(playerID) != nil
}

func (service *Service) RoomHasSpace(code string) bool {
	rm, err := service.roomStore.Find(code)
	if err != nil {
		return false
	}
	return !rm.HasOpponent()
}

func (service *Service) SetDeck(code string, playerID string, cards []int) (*room.Room, error) {
	if err := game.ValidateDeck(cards); err != nil {
		return nil, err
	}
	rm, err := service.roomStore.Find(code)
	if err != nil {
		return nil, err
	}
	member := rm.FindMemberByPlayerID(playerID)
	if member != nil {
		member.HasDeck = true
		gameInstance := service.ensureGame(code)
		gameInstance.SetDeck(playerID, cards)
	}
	return rm, nil
}

func (service *Service) Leave(code string, playerID string) {
	rm, err := service.roomStore.Find(code)
	if err != nil {
		return
	}
	rm.RemoveMember(playerID)
	if !rm.HasOpponent() {
		rm.State = room.StateWaitingForOpponent
	}
	service.broadcastRoomState(rm)
}

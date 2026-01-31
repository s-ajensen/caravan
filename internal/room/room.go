package room

type RoomState int

const (
	StateWaitingForOpponent RoomState = iota
	StateWaitingForReady
	StatePlaying
)

type Member struct {
	PlayerID string
	Ready    bool
	HasDeck  bool
}

type Room struct {
	Code    string
	Members []Member
	State   RoomState
}

func (room *Room) FindMemberByPlayerID(playerID string) *Member {
	for index := range room.Members {
		if room.Members[index].PlayerID == playerID {
			return &room.Members[index]
		}
	}
	return nil
}

func (room *Room) Creator() string {
	if len(room.Members) > 0 {
		return room.Members[0].PlayerID
	}
	return ""
}

func (room *Room) Opponent() string {
	if len(room.Members) > 1 {
		return room.Members[1].PlayerID
	}
	return ""
}

func (room *Room) AddMember(playerID string) {
	room.Members = append(room.Members, Member{PlayerID: playerID})
}

func (room *Room) MarkReady(playerID string) {
	member := room.FindMemberByPlayerID(playerID)
	if member != nil {
		member.Ready = true
	}
}

func (room *Room) MemberHasDeck(playerID string) bool {
	member := room.FindMemberByPlayerID(playerID)
	return member != nil && member.HasDeck
}

func (room *Room) AllReady() bool {
	for _, member := range room.Members {
		if !member.Ready {
			return false
		}
	}
	return true
}

func (room *Room) HasOpponent() bool {
	return room.Opponent() != ""
}

func (room *Room) RemoveMember(playerID string) {
	for index, member := range room.Members {
		if member.PlayerID == playerID {
			room.Members = append(room.Members[:index], room.Members[index+1:]...)
			return
		}
	}
}

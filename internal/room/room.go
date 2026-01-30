package room

type MemberRole int

const (
	RoleCreator MemberRole = iota
	RoleOpponent
)

type RoomState int

const (
	StateWaitingForOpponent RoomState = iota
	StateWaitingForReady
	StatePlaying
)

type Member struct {
	PlayerID string
	Role     MemberRole
	Ready    bool
	HasDeck  bool
	Deck     []int
	Hand     []int
}

type Room struct {
	Code    string
	Members []Member
	State   RoomState
}

func (room *Room) findMemberByRole(role MemberRole) string {
	for _, member := range room.Members {
		if member.Role == role {
			return member.PlayerID
		}
	}
	return ""
}

func (room *Room) findMemberByPlayerID(playerID string) *Member {
	for index := range room.Members {
		if room.Members[index].PlayerID == playerID {
			return &room.Members[index]
		}
	}
	return nil
}

func (room *Room) Creator() string {
	return room.findMemberByRole(RoleCreator)
}

func (room *Room) Opponent() string {
	return room.findMemberByRole(RoleOpponent)
}

func (room *Room) AddMember(playerID string, role MemberRole) {
	room.Members = append(room.Members, Member{PlayerID: playerID, Role: role})
}

func (room *Room) MarkReady(playerID string) {
	member := room.findMemberByPlayerID(playerID)
	if member != nil {
		member.Ready = true
	}
}

func (room *Room) SetDeck(playerID string, cards []int) {
	member := room.findMemberByPlayerID(playerID)
	if member != nil {
		member.HasDeck = true
		member.Deck = cards
	}
}

func (room *Room) MemberHasDeck(playerID string) bool {
	member := room.findMemberByPlayerID(playerID)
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

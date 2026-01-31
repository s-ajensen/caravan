package match

type Conn interface {
	WriteMessage(messageType int, data []byte) error
	Close() error
}

type Hub struct {
	connections map[string][]Conn
}

func NewHub() *Hub {
	return &Hub{
		connections: make(map[string][]Conn),
	}
}

func (hub *Hub) Register(code string, conn Conn) {
	hub.connections[code] = append(hub.connections[code], conn)
}

func (hub *Hub) ConnectionCount(code string) int {
	return len(hub.connections[code])
}

func (hub *Hub) Broadcast(code string, message []byte) {
	for _, conn := range hub.connections[code] {
		conn.WriteMessage(1, message)
	}
}

func (hub *Hub) Unregister(code string, conn Conn) {
	conns := hub.connections[code]
	for index, existing := range conns {
		if existing == conn {
			hub.connections[code] = append(conns[:index], conns[index+1:]...)
			return
		}
	}
}

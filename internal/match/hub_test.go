package match

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

type mockConn struct {
	messages [][]byte
}

func (conn *mockConn) WriteMessage(messageType int, data []byte) error {
	conn.messages = append(conn.messages, data)
	return nil
}

func (conn *mockConn) Close() error {
	return nil
}

func TestHub_Register_TracksConnection(t *testing.T) {
	hub := NewHub()
	conn := &mockConn{}

	hub.Register("ABCD", conn)

	assert.Equal(t, 1, hub.ConnectionCount("ABCD"))
}

func TestHub_Broadcast_SendsMessageToAllConnections(t *testing.T) {
	hub := NewHub()
	conn1 := &mockConn{}
	conn2 := &mockConn{}
	hub.Register("ABCD", conn1)
	hub.Register("ABCD", conn2)

	hub.Broadcast("ABCD", []byte("hello"))

	assert.Equal(t, [][]byte{[]byte("hello")}, conn1.messages)
	assert.Equal(t, [][]byte{[]byte("hello")}, conn2.messages)
}

func TestHub_Unregister_RemovesConnection(t *testing.T) {
	hub := NewHub()
	conn := &mockConn{}
	hub.Register("ABCD", conn)

	hub.Unregister("ABCD", conn)

	assert.Equal(t, 0, hub.ConnectionCount("ABCD"))
}

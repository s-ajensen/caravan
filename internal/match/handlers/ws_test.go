package handlers

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/gorilla/websocket"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"caravan/internal/game"
	"caravan/internal/match"
	"caravan/internal/room"
)

func newWSTestServer(handler *WSHandler, code string) *httptest.Server {
	return httptest.NewServer(http.HandlerFunc(func(writer http.ResponseWriter, request *http.Request) {
		request.SetPathValue("code", code)
		handler.ServeHTTP(writer, request)
	}))
}

func wsURLForServer(server *httptest.Server, code string) string {
	return "ws" + strings.TrimPrefix(server.URL, "http") + "/match/" + code + "/ws"
}

func TestWSHandler_RegistersConnectionWithHub(t *testing.T) {
	hub := match.NewHub()
	handler := NewWSHandler(hub)
	server := newWSTestServer(handler, "ABCD")
	defer server.Close()

	conn, _, err := websocket.DefaultDialer.Dial(wsURLForServer(server, "ABCD"), nil)
	require.NoError(t, err)
	defer conn.Close()

	assert.Equal(t, 1, hub.ConnectionCount("ABCD"))
}

func TestWSHandler_UnregistersOnClose(t *testing.T) {
	hub := match.NewHub()
	handler := NewWSHandler(hub)
	server := newWSTestServer(handler, "ABCD")
	defer server.Close()
	conn, _, err := websocket.DefaultDialer.Dial(wsURLForServer(server, "ABCD"), nil)
	require.NoError(t, err)

	conn.Close()
	time.Sleep(10 * time.Millisecond)

	assert.Equal(t, 0, hub.ConnectionCount("ABCD"))
}

func TestWSHandler_RemovesPlayerFromRoomOnDisconnect(t *testing.T) {
	hub := match.NewHub()
	roomStore := room.NewMemoryStore()
	gameStore := game.NewMemoryStore()
	service := match.NewService(roomStore, gameStore)
	code, _ := service.Create("Alice")
	service.Join(code, "Bob")
	handler := NewWSHandlerWithService(hub, service)
	server := newWSTestServer(handler, code)
	defer server.Close()
	header := http.Header{}
	header.Add("Cookie", PlayerCookieName+"=Bob")
	conn, _, err := websocket.DefaultDialer.Dial(wsURLForServer(server, code), header)
	require.NoError(t, err)

	conn.Close()
	time.Sleep(10 * time.Millisecond)

	assert.False(t, service.IsMember(code, "Bob"))
}

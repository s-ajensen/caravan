package handlers

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestLobbyHandler_GET_ReturnsJoinFormWithRoomCodeWhenRoomHasSpace(t *testing.T) {
	service, _ := newTestService()
	code, _ := service.Create("Alice")
	handler := NewLobbyHandler(service)
	request := httptest.NewRequest(http.MethodGet, "/match/"+code, nil)
	request.SetPathValue("code", code)
	recorder := httptest.NewRecorder()

	handler.ServeHTTP(recorder, request)

	assert.Equal(t, http.StatusOK, recorder.Code)
	body := recorder.Body.String()
	assert.Contains(t, body, code)
	assert.Contains(t, body, `name="name"`)
}

func TestLobbyHandler_GET_ReturnsForbiddenForNonMemberWhenRoomIsFull(t *testing.T) {
	service, _ := newTestService()
	code, _ := service.Create("Alice")
	service.Join(code, "Bob")
	handler := NewLobbyHandler(service)
	request := httptest.NewRequest(http.MethodGet, "/match/"+code, nil)
	request.SetPathValue("code", code)
	request.AddCookie(&http.Cookie{Name: PlayerCookieName, Value: "Stranger"})
	recorder := httptest.NewRecorder()

	handler.ServeHTTP(recorder, request)

	assert.Equal(t, http.StatusForbidden, recorder.Code)
}

func TestLobbyHandler_GET_JoinFormSubmitsToJoinEndpointViaPost(t *testing.T) {
	service, _ := newTestService()
	code, _ := service.Create("Alice")
	handler := NewLobbyHandler(service)
	request := httptest.NewRequest(http.MethodGet, "/match/"+code, nil)
	request.SetPathValue("code", code)
	recorder := httptest.NewRecorder()

	handler.ServeHTTP(recorder, request)

	body := recorder.Body.String()
	assert.Contains(t, body, `action="/match/`+code+`/join"`)
	assert.Contains(t, body, `method="POST"`)
}

func TestLobbyHandler_GET_ReturnsGameOngoingWhenRoomIsFull(t *testing.T) {
	service, _ := newTestService()
	code, _ := service.Create("Alice")
	service.Join(code, "Bob")
	handler := NewLobbyHandler(service)
	request := httptest.NewRequest(http.MethodGet, "/match/"+code, nil)
	request.SetPathValue("code", code)
	recorder := httptest.NewRecorder()

	handler.ServeHTTP(recorder, request)

	assert.Contains(t, recorder.Body.String(), "already in progress")
}

func TestLobbyHandler_GET_ReturnsJoinFormForNonMemberWhenRoomHasSpace(t *testing.T) {
	service, _ := newTestService()
	code, _ := service.Create("Alice")
	service.Join(code, "Bob")
	service.Leave(code, "Alice")
	handler := NewLobbyHandler(service)
	request := httptest.NewRequest(http.MethodGet, "/match/"+code, nil)
	request.SetPathValue("code", code)
	request.AddCookie(&http.Cookie{Name: PlayerCookieName, Value: "Alice"})
	recorder := httptest.NewRecorder()

	handler.ServeHTTP(recorder, request)

	assert.Equal(t, http.StatusOK, recorder.Code)
}

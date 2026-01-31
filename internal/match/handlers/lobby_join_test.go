package handlers

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestLobbyJoinHandler_POST_RedirectsToLobby(t *testing.T) {
	service, _ := newTestService()
	code, _ := service.Create("Alice")
	handler := NewLobbyJoinHandler(service)
	request := httptest.NewRequest(http.MethodPost, "/match/"+code+"/join", strings.NewReader("name=Bob"))
	request.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	request.SetPathValue("code", code)
	recorder := httptest.NewRecorder()

	handler.ServeHTTP(recorder, request)

	assert.Equal(t, http.StatusSeeOther, recorder.Code)
	assert.Equal(t, "/match/"+code, recorder.Header().Get("Location"))
}

func TestLobbyJoinHandler_POST_SetsPlayerCookie(t *testing.T) {
	service, _ := newTestService()
	code, _ := service.Create("Alice")
	handler := NewLobbyJoinHandler(service)
	request := httptest.NewRequest(http.MethodPost, "/match/"+code+"/join", strings.NewReader("name=Bob"))
	request.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	request.SetPathValue("code", code)
	recorder := httptest.NewRecorder()

	handler.ServeHTTP(recorder, request)

	playerCookieValue := findCookieValue(recorder.Result().Cookies(), PlayerCookieName)
	assert.Equal(t, "Bob", playerCookieValue)
}

func TestLobbyJoinHandler_POST_AddsPlayerToRoom(t *testing.T) {
	service, _ := newTestService()
	code, _ := service.Create("Alice")
	handler := NewLobbyJoinHandler(service)
	request := httptest.NewRequest(http.MethodPost, "/match/"+code+"/join", strings.NewReader("name=Bob"))
	request.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	request.SetPathValue("code", code)
	recorder := httptest.NewRecorder()

	handler.ServeHTTP(recorder, request)

	assert.True(t, service.IsMember(code, "Bob"))
}

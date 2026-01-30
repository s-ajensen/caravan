package handlers

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestJoinHandler_GET_ReturnsFormPage(t *testing.T) {
	service, _ := newTestService()
	handler := &JoinHandler{service: service}
	request := httptest.NewRequest(http.MethodGet, "/match/join", nil)
	recorder := httptest.NewRecorder()

	handler.ServeHTTP(recorder, request)

	assert.Contains(t, recorder.Body.String(), "<!DOCTYPE html>")
	assert.Contains(t, recorder.Body.String(), "Enter room code")
}

func TestJoinHandler_JoinsRoomAndReturnsOK(t *testing.T) {
	service, roomStore := newTestService()
	code, _ := service.Create("player-alice")
	handler := &JoinHandler{service: service}
	request := httptest.NewRequest(http.MethodPost, "/match/join", strings.NewReader("code="+code))
	request.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	recorder := httptest.NewRecorder()

	handler.ServeHTTP(recorder, request)

	assert.Equal(t, http.StatusOK, recorder.Code)
	joinedRoom, _ := roomStore.Find(code)
	assert.True(t, joinedRoom.HasOpponent())
	assert.Contains(t, recorder.Body.String(), "<!DOCTYPE html>")
	assert.Contains(t, recorder.Body.String(), code)
}

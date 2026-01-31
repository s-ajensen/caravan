package handlers

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestCreateHandler_POST_CreatesRoom(t *testing.T) {
	service, roomStore := newTestService()
	handler := &CreateHandler{service: service}
	request := httptest.NewRequest(http.MethodPost, "/match/create", strings.NewReader("name=Alice"))
	request.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	recorder := httptest.NewRecorder()

	handler.ServeHTTP(recorder, request)

	location := recorder.Header().Get("Location")
	code := strings.TrimPrefix(location, "/match/")
	room, _ := roomStore.Find(code)
	assert.NotNil(t, room)
}

func TestCreateHandler_POST_UsesNameFromFormData(t *testing.T) {
	service, roomStore := newTestService()
	handler := &CreateHandler{service: service}
	request := httptest.NewRequest(http.MethodPost, "/match/create", strings.NewReader("name=Alice"))
	request.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	recorder := httptest.NewRecorder()

	handler.ServeHTTP(recorder, request)

	location := recorder.Header().Get("Location")
	roomCode := strings.TrimPrefix(location, "/match/")
	createdRoom, _ := roomStore.Find(roomCode)
	assert.Equal(t, "Alice", createdRoom.Creator())
}

func TestCreateHandler_POST_SetsPlayerCookie(t *testing.T) {
	service, _ := newTestService()
	handler := &CreateHandler{service: service}
	request := httptest.NewRequest(http.MethodPost, "/match/create", strings.NewReader("name=Alice"))
	request.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	recorder := httptest.NewRecorder()

	handler.ServeHTTP(recorder, request)

	playerCookieValue := findCookieValue(recorder.Result().Cookies(), PlayerCookieName)
	assert.Equal(t, "Alice", playerCookieValue)
}

func TestCreateHandler_POST_RedirectsToLobby(t *testing.T) {
	service, _ := newTestService()
	handler := NewCreateHandler(service)
	body := strings.NewReader("name=Alice")
	request := httptest.NewRequest(http.MethodPost, "/match/create", body)
	request.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	recorder := httptest.NewRecorder()

	handler.ServeHTTP(recorder, request)

	assert.Equal(t, http.StatusSeeOther, recorder.Code)
	location := recorder.Header().Get("Location")
	assert.Regexp(t, `^/match/[A-Z0-9]{4}$`, location)
}

func TestCreateFormHandler_ReturnsNameForm(t *testing.T) {
	handler := NewCreateFormHandler()
	request := httptest.NewRequest(http.MethodGet, "/match/create/form", nil)
	recorder := httptest.NewRecorder()

	handler.ServeHTTP(recorder, request)

	body := recorder.Body.String()
	assert.Contains(t, body, `name="name"`)
}

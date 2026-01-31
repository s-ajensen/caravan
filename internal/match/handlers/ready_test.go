package handlers

import (
	"net/http"
	"net/http/httptest"
	"strconv"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestReadyHandler_POST_ReturnsLobbyPage(t *testing.T) {
	service, _ := newTestService()
	code, _ := service.Create("player-alice")
	service.Join(code, "player-bob")
	cards := buildCardFormData(30)
	service.SetDeck(code, "player-alice", parseCardIDs(cards))
	handler := &ReadyHandler{service: service}
	request := httptest.NewRequest(http.MethodPost, "/match/"+code+"/ready", strings.NewReader(cards))
	request.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	request.SetPathValue("code", code)
	request.AddCookie(&http.Cookie{Name: PlayerCookieName, Value: "player-alice"})
	recorder := httptest.NewRecorder()

	handler.ServeHTTP(recorder, request)

	assert.Contains(t, recorder.Body.String(), "<!DOCTYPE html>")
}

func TestReadyHandler_POST_MarksPlayerReady(t *testing.T) {
	service, roomStore := newTestService()
	code, _ := service.Create("player-alice")
	service.Join(code, "player-bob")
	cards := buildCardFormData(30)
	handler := &ReadyHandler{service: service}
	request := httptest.NewRequest(http.MethodPost, "/match/"+code+"/ready", strings.NewReader(cards))
	request.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	request.SetPathValue("code", code)
	request.AddCookie(&http.Cookie{Name: PlayerCookieName, Value: "player-alice"})
	recorder := httptest.NewRecorder()

	handler.ServeHTTP(recorder, request)

	foundRoom, _ := roomStore.Find(code)
	member := foundRoom.FindMemberByPlayerID("player-alice")
	assert.True(t, member.Ready)
}

func buildCardFormData(count int) string {
	var parts []string
	for index := 0; index < count; index++ {
		parts = append(parts, "cards="+strconv.Itoa(index))
	}
	return strings.Join(parts, "&")
}

func parseCardIDs(formData string) []int {
	pairs := strings.Split(formData, "&")
	ids := make([]int, len(pairs))
	for index, pair := range pairs {
		value := strings.TrimPrefix(pair, "cards=")
		ids[index], _ = strconv.Atoi(value)
	}
	return ids
}

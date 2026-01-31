package handlers

import (
	"caravan/internal/match"
	"net/http"
)

type LobbyHandler struct {
	service *match.Service
}

func NewLobbyHandler(service *match.Service) *LobbyHandler {
	return &LobbyHandler{service: service}
}

func joinPage(code string) string {
	return `<!DOCTYPE html>
<html lang="en">
<head>
  <meta charset="UTF-8">
  <meta name="viewport" content="width=device-width, initial-scale=1.0">
  <title>Caravan - Join Match</title>
  <link rel="stylesheet" href="/static/style.css">
</head>
<body>
  <div class="container">
    <header>
      <h1>Caravan</h1>
      <p class="subtitle">Join Match</p>
    </header>

    <hr class="divider">

    <section class="section">
      <h2 class="section-title">Room Code</h2>
      <div class="room-code">` + code + `</div>
    </section>

    <form method="POST" action="/match/` + code + `/join">
      <section class="section">
        <h2 class="section-title">Enter Your Name</h2>
        <div class="input-group">
          <input type="text" name="name" placeholder="Your name" required autofocus>
        </div>
        <button type="submit" class="btn">Join Match</button>
      </section>
    </form>

    <hr class="divider">

    <footer class="footer">
      ROBCO INDUSTRIES UNIFIED OPERATING SYSTEM<br>
      COPYRIGHT 2075-2077 ROBCO INDUSTRIES
    </footer>
  </div>
</body>
</html>`
}

func gameOngoingPage(code string) string {
	return `<!DOCTYPE html>
<html lang="en">
<head>
  <meta charset="UTF-8">
  <meta name="viewport" content="width=device-width, initial-scale=1.0">
  <title>Caravan - Game In Progress</title>
  <link rel="stylesheet" href="/static/style.css">
</head>
<body>
  <div class="container">
    <header>
      <h1>Caravan</h1>
      <p class="subtitle">Game In Progress</p>
    </header>

    <hr class="divider">

    <section class="section">
      <h2 class="section-title">Room Code</h2>
      <div class="room-code">` + code + `</div>
    </section>

    <div class="status status-waiting">
      This match is already in progress<span class="blink">_</span>
    </div>

    <section class="section">
      <a href="/" class="btn">Return Home</a>
    </section>

    <hr class="divider">

    <footer class="footer">
      ROBCO INDUSTRIES UNIFIED OPERATING SYSTEM<br>
      COPYRIGHT 2075-2077 ROBCO INDUSTRIES
    </footer>
  </div>
</body>
</html>`
}

func renderJoinPage(writer http.ResponseWriter, code string) {
	writer.Header().Set("Content-Type", "text/html; charset=utf-8")
	writer.Write([]byte(joinPage(code)))
}

func renderGameOngoingPage(writer http.ResponseWriter, code string) {
	writer.Header().Set("Content-Type", "text/html; charset=utf-8")
	writer.Write([]byte(gameOngoingPage(code)))
}

func hasPlayerCookie(request *http.Request) bool {
	_, err := request.Cookie(PlayerCookieName)
	return err == nil
}

func (handler *LobbyHandler) isMember(request *http.Request, code string) bool {
	cookie, err := request.Cookie(PlayerCookieName)
	if err != nil {
		return false
	}
	return handler.service.IsMember(code, cookie.Value)
}

func (handler *LobbyHandler) ServeHTTP(writer http.ResponseWriter, request *http.Request) {
	code := request.PathValue("code")
	if handler.isMember(request, code) {
		renderHTML(writer, "lobby.html", LobbyData{Code: code, Cards: allCards()})
		return
	}
	if handler.service.RoomHasSpace(code) {
		renderJoinPage(writer, code)
		return
	}
	if hasPlayerCookie(request) {
		writer.WriteHeader(http.StatusForbidden)
		return
	}
	renderGameOngoingPage(writer, code)
}

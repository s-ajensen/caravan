package handlers

import (
	"caravan/internal/game"
	"caravan/internal/match"
	"embed"
	"html/template"
	"net/http"
)

//go:embed templates/*.html
var templateFS embed.FS

var templates = template.Must(template.ParseFS(templateFS, "templates/*.html"))

type Card struct {
	ID   int
	Name string
}

func allCards() []Card {
	cards := make([]Card, 54)
	for index := 0; index < 54; index++ {
		cards[index] = Card{ID: index, Name: game.CardName(index)}
	}
	return cards
}

type LobbyData struct {
	Code  string
	Cards []Card
}

const PlayerCookieName = "player"

func setPlayerCookie(writer http.ResponseWriter, name string) {
	http.SetCookie(writer, &http.Cookie{Name: PlayerCookieName, Value: name})
}

func renderHTML(writer http.ResponseWriter, templateName string, data any) {
	writer.Header().Set("Content-Type", "text/html; charset=utf-8")
	templates.ExecuteTemplate(writer, templateName, data)
}

type CreateHandler struct {
	service *match.Service
}

func NewCreateHandler(service *match.Service) *CreateHandler {
	return &CreateHandler{service: service}
}

func (handler *CreateHandler) ServeHTTP(writer http.ResponseWriter, request *http.Request) {
	request.ParseForm()
	name := request.FormValue("name")
	code, _ := handler.service.Create(name)
	setPlayerCookie(writer, name)
	http.Redirect(writer, request, "/match/"+code, http.StatusSeeOther)
}

type CreateFormHandler struct{}

func NewCreateFormHandler() *CreateFormHandler {
	return &CreateFormHandler{}
}

func (handler *CreateFormHandler) ServeHTTP(writer http.ResponseWriter, request *http.Request) {
	writer.Header().Set("Content-Type", "text/html; charset=utf-8")
	writer.Write([]byte(`
		<form action="/match/create" method="POST" class="inline-form">
			<h3 class="section-title">Enter your name</h3>
			<div class="input-group">
				<input type="text" name="name" placeholder="Your name" required autofocus>
			</div>
			<button type="submit" class="btn">Create Match</button>
		</form>
	`))
}

package handlers

import (
	"caravan/internal/match"
	"embed"
	"html/template"
	"net/http"
)

//go:embed templates/*.html
var templateFS embed.FS

var templates = template.Must(template.ParseFS(templateFS, "templates/*.html"))

type LobbyData struct {
	Code string
}

type CreateHandler struct {
	service *match.Service
}

func NewCreateHandler(service *match.Service) *CreateHandler {
	return &CreateHandler{service: service}
}

func (handler *CreateHandler) ServeHTTP(writer http.ResponseWriter, request *http.Request) {
	code, _ := handler.service.Create("player")
	writer.Header().Set("Content-Type", "text/html; charset=utf-8")
	writer.WriteHeader(http.StatusCreated)
	templates.ExecuteTemplate(writer, "lobby.html", LobbyData{Code: code})
}

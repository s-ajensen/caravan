package web

import (
	"io/fs"
	"net/http"

	"caravan/internal/match"
	matchhandlers "caravan/internal/match/handlers"
)

func NewRouter(service *match.Service, hub *match.Hub) http.Handler {
	mux := http.NewServeMux()

	staticFiles, _ := fs.Sub(staticFS, "static")
	mux.Handle("GET /static/", http.StripPrefix("/static/", http.FileServer(http.FS(staticFiles))))

	mux.Handle("GET /{$}", &SplashHandler{})
	mux.Handle("GET /match/create/form", matchhandlers.NewCreateFormHandler())
	mux.Handle("GET /match/join/form", matchhandlers.NewJoinFormHandler())
	mux.Handle("POST /match/create", matchhandlers.NewCreateHandler(service))
	mux.Handle("POST /match/{code}/join", matchhandlers.NewLobbyJoinHandler(service))
	mux.Handle("POST /match/{code}/ready", matchhandlers.NewReadyHandler(service))
	mux.Handle("GET /match/{code}/ws", matchhandlers.NewWSHandlerWithService(hub, service))
	mux.Handle("GET /match/{code}", matchhandlers.NewLobbyHandler(service))

	return mux
}

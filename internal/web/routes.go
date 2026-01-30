package web

import (
	"io/fs"
	"net/http"

	"caravan/internal/match"
	matchhandlers "caravan/internal/match/handlers"
)

func NewRouter(service *match.Service) http.Handler {
	mux := http.NewServeMux()

	staticFiles, _ := fs.Sub(staticFS, "static")
	mux.Handle("GET /static/", http.StripPrefix("/static/", http.FileServer(http.FS(staticFiles))))

	mux.Handle("GET /{$}", &SplashHandler{})
	mux.Handle("POST /match/create", matchhandlers.NewCreateHandler(service))
	mux.Handle("GET /match/join", matchhandlers.NewJoinHandler(service))
	mux.Handle("POST /match/join", matchhandlers.NewJoinHandler(service))

	return mux
}

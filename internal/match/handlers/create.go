package handlers

import (
	"caravan/internal/match"
	"net/http"
)

type CreateHandler struct {
	service *match.Service
}

func NewCreateHandler(service *match.Service) *CreateHandler {
	return &CreateHandler{service: service}
}

func (handler *CreateHandler) ServeHTTP(writer http.ResponseWriter, request *http.Request) {
	code, _ := handler.service.Create("player")
	writer.WriteHeader(http.StatusCreated)
	writer.Write([]byte(code))
}

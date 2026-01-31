package handlers

import (
	"net/http"
)

type JoinFormHandler struct{}

func NewJoinFormHandler() *JoinFormHandler {
	return &JoinFormHandler{}
}

func (handler *JoinFormHandler) ServeHTTP(writer http.ResponseWriter, request *http.Request) {
	writer.Header().Set("Content-Type", "text/html; charset=utf-8")
	writer.Write([]byte(`
		<form class="inline-form" onsubmit="event.preventDefault(); window.location.href='/match/' + this.code.value.toUpperCase();">
			<h3 class="section-title">Enter room code</h3>
			<div class="input-group">
				<input type="text" name="code" placeholder="Room code" required autofocus>
			</div>
			<button type="submit" class="btn">Join Match</button>
		</form>
	`))
}

package handlers

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestJoinFormHandler_ReturnsCodeForm(t *testing.T) {
	handler := NewJoinFormHandler()
	request := httptest.NewRequest(http.MethodGet, "/match/join/form", nil)
	recorder := httptest.NewRecorder()

	handler.ServeHTTP(recorder, request)

	body := recorder.Body.String()
	assert.Contains(t, body, `name="code"`)
}

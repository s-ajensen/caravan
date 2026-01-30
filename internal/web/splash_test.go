package web

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestSplashHandler_ReturnsPageWithMatchButtons(t *testing.T) {
	handler := &SplashHandler{}
	request := httptest.NewRequest(http.MethodGet, "/", nil)
	recorder := httptest.NewRecorder()

	handler.ServeHTTP(recorder, request)

	body := recorder.Body.String()
	assert.True(t, strings.Contains(body, "Create Match"), "expected 'Create Match' in response body")
	assert.True(t, strings.Contains(body, "Join Match"), "expected 'Join Match' in response body")
}

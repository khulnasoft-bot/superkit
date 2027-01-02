package csrf

import (
	"net/http/httptest"
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestGenerateTokenProducesUniqueTokens(t *testing.T) {
	seen := make(map[string]struct{}, 100)
	for range 100 {
		token := GenerateToken(nil)
		assert.Len(t, token, csrfTokenLength)
		if _, ok := seen[token]; ok {
			t.Fatalf("duplicate token generated: %q", token)
		}
		seen[token] = struct{}{}
	}
}

func TestSetCSRTCookieIsReadableByJS(t *testing.T) {
	req := httptest.NewRequest("GET", "/", nil)
	w := httptest.NewRecorder()

	SetCSRTCookie(w, req, "token-value")

	cookies := w.Result().Cookies()
	assert.Len(t, cookies, 1)
	assert.False(t, cookies[0].HttpOnly, "cookie must be readable by JavaScript for the double-submit pattern")
	assert.Equal(t, "csrf_token", cookies[0].Name)
	assert.Equal(t, "token-value", cookies[0].Value)
}

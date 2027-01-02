package csrf

import (
	"crypto/rand"
	"math/big"
	"net/http"

	"github.com/gorilla/sessions"
)

// Init is retained for compatibility. CSRF tokens are validated with the
// double-submit cookie pattern, so the session store is no longer needed.
//
// Deprecated: this function is a no-op and will be removed in a future release.
func Init(*sessions.CookieStore) {}

const csrfTokenLength = 32

func GenerateToken(session *sessions.Session) string {
	if session != nil {
		if session.Values["csrf_token"] == nil {
			session.Values["csrf_token"] = randomString(csrfTokenLength)
		}
		return session.Values["csrf_token"].(string)
	}
	return randomString(csrfTokenLength)
}

func randomString(n int) string {
	const letters = "abcdefghijklmnopqrstuvwxyzABCDEFGHIJKLMNOPQRSTUVWXYZ0123456789"
	max := big.NewInt(int64(len(letters)))
	b := make([]byte, n)
	for i := range b {
		idx, err := rand.Int(rand.Reader, max)
		if err != nil {
			panic(err)
		}
		b[i] = letters[idx.Int64()]
	}
	return string(b)
}

func SetCSRTCookie(w http.ResponseWriter, r *http.Request, token string) {
	http.SetCookie(w, &http.Cookie{
		Name:  "csrf_token",
		Value: token,
		Path:  "/",
		// Not HttpOnly: the double-submit pattern requires client-side
		// JavaScript to read this cookie and echo it in X-CSRF-Token.
		HttpOnly: false,
		SameSite: http.SameSiteStrictMode,
		Secure:   r.TLS != nil,
	})
}

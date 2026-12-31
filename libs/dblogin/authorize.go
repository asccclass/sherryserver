package DBLoginService

import (
	"crypto/subtle"
	"fmt"
	"net/http"
)

func (app *DBLoginService) Authorize(r *http.Request) error {
	name := r.FormValue("username")
	user, ok := app.users[name]
	if !ok {
		return fmt.Errorf("Unauthorized")
	}

	// Get the session token from the cookie（只存雜湊值，用常數時間比對）
	st, err := r.Cookie("session_token")
	if err != nil || st.Value == "" || subtle.ConstantTimeCompare([]byte(hashToken(st.Value)), []byte(user.SessionToken)) != 1 {
		return fmt.Errorf("Unauthorized")
	}

	// get the CSRF token from the headers
	csrf := r.Header.Get("X-CSRF-Token")
	if csrf == "" || subtle.ConstantTimeCompare([]byte(hashToken(csrf)), []byte(user.CSRFToken)) != 1 {
		return fmt.Errorf("Unauthorized")
	}

	return nil
}

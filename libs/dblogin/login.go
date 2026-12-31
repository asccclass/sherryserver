package DBLoginService

import (
	"fmt"
	"net/http"
	"time"
)

func (app *DBLoginService) login(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "Invalid method", http.StatusMethodNotAllowed)
		return
	}
	name := r.FormValue("username")
	pass := r.FormValue("password")
	key := r.RemoteAddr + "|" + name
	if app.loginBlocked(key) {
		http.Error(w, "Too many login attempts", http.StatusTooManyRequests)
		return
	}

	user, ok := app.users[name]
	if !ok || !app.checkPasswordHash(pass, user.HashedPassword) {
		app.recordLoginFailure(key)
		http.Error(w, "Invalid username or password", http.StatusUnauthorized)
		return
	}
	app.clearLoginFailures(key)

	sessionToken := app.generateToken(32)
	csrfToken := app.generateToken(32)

	http.SetCookie(w, &http.Cookie{
		Name:     "session_token",
		Value:    sessionToken,
		Expires:  time.Now().Add(24 * time.Hour),
		HttpOnly: true,
		SameSite: http.SameSiteStrictMode,
		Secure:   true,
	})

	// set CSRF token in a cookeie
	http.SetCookie(w, &http.Cookie{
		Name:     "csrf_token",
		Value:    csrfToken,
		Expires:  time.Now().Add(24 * time.Hour),
		HttpOnly: false, // Needs to be accessible to the client-side
		SameSite: http.SameSiteStrictMode,
		Secure:   true,
	})

	// 只存 token 的雜湊值，明文只存在 cookie/header
	user.SessionToken = hashToken(sessionToken)
	user.CSRFToken = hashToken(csrfToken)
	app.users[name] = user

	fmt.Fprintln(w, "Login successful!")
}

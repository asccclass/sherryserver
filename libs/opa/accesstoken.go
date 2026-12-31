package SryOPA

import (
	"crypto/subtle"
	"encoding/json"
	"net/http"
)

type ApplicationRecord struct {
	ClientID     string `json:"appName"`
	User         string `json:"clientID"`
	ClientSecret string `json:"clientSecret"`
	Deadline     string `json:"deadline"`
}
type ApplicationRecords struct {
	Apps []ApplicationRecord `json:"Applications"`
}

func (app *SryOpa) getAccessTokenFromWeb(w http.ResponseWriter, r *http.Request) {
	clientToken, err := bearer(r)
	if err != nil {
		// 對外只回通用訊息，細節不洩漏
		http.Error(w, "unauthorized", http.StatusUnauthorized)
		return
	}
	claims, err := app.parseToken(clientToken)
	if err != nil {
		http.Error(w, "unauthorized", http.StatusUnauthorized)
		return
	}
	content, err := app.ReadPolicy(app.OpaFile)
	if err != nil {
		http.Error(w, "internal error", http.StatusInternalServerError)
		return
	}
	var apps ApplicationRecords
	if err = json.Unmarshal(content, &apps); err != nil {
		http.Error(w, "internal error", http.StatusInternalServerError)
		return
	}
	system, _ := claims["iss"].(string)
	user, _ := claims["sub"].(string)
	// ClientSecret 透過 X-Client-Secret 標頭或 clientSecret 查詢參數傳入。
	provided := r.Header.Get("X-Client-Secret")
	if provided == "" {
		provided = r.URL.Query().Get("clientSecret")
	}
	allowed := false
	for _, a := range apps.Apps {
		if a.ClientID == system && a.User == user {
			if a.ClientSecret == "" || provided == "" || subtle.ConstantTimeCompare([]byte(provided), []byte(a.ClientSecret)) != 1 {
				http.Error(w, "clientSecret invalid", http.StatusUnauthorized)
				return
			}
			allowed = true
			break
		}
	}
	if !allowed {
		http.Error(w, "clientID not found", http.StatusUnauthorized)
		return
	}
	token, err := app.newToken(system, user)
	if err != nil {
		http.Error(w, "internal error", http.StatusInternalServerError)
		return
	}
	w.Header().Set("Content-Type", "application/json; charset=UTF-8")
	json.NewEncoder(w).Encode(map[string]string{"accessToken": token})
}

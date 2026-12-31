package SryOPA

import (
	"encoding/json"
	"net/http"
)

func (app *SryOpa) Authorize(next http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if err := app.CheckRightsFromMiddleWare(w, r); err != nil {
			w.WriteHeader(http.StatusUnauthorized)
			// 對外只回通用訊息，細節不洩漏
			_ = json.NewEncoder(w).Encode(map[string]string{"errMsg": "unauthorized"})
			return
		}
		next(w, r)
	}
}

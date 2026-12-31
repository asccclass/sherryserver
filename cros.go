/*
StaticServer CROS 公用程式
Go 1.25 introduced a new http.CrossOriginProtection middleware to the standard library
  - The new http.CrossOriginProtection middleware works by checking the values in a request's Sec-Fetch-Site and
    Origin headers to determine where the request is coming from, and will send a 403 Forbidden response.
*/
package SherryServer

import (
	"net/http"
	"strings"
)

// handleCORS 設定 CORS 回應標頭；僅在 Origin 與方法與允許清單完全相等時回顯。
// 回傳 true 表示已處理 preflight（OPTIONS + Access-Control-Request-Method），
// 不應再呼叫 next handler。
func (srv *Server) handleCORS(w http.ResponseWriter, r *http.Request) bool {
	if srv.OriginAllow != nil && srv.OriginAllow.PatternNum != 0 {
		if origin := r.Header.Get("Origin"); origin != "" && srv.OriginAllow.ContainsExact(origin) {
			w.Header().Set("Access-Control-Allow-Origin", origin)
			w.Header().Add("Vary", "Origin")
		}
	}
	if srv.MethodAllow != nil && srv.MethodAllow.PatternNum != 0 {
		if method := strings.ToUpper(r.Header.Get("Access-Control-Request-Method")); method != "" && srv.MethodAllow.ContainsExact(method) {
			if methods := srv.MethodAllow.GetPattern(", "); methods != "" {
				w.Header().Set("Access-Control-Allow-Methods", methods)
			}
		}
	}
	if r.Method == http.MethodOptions && r.Header.Get("Access-Control-Request-Method") != "" {
		w.WriteHeader(http.StatusNoContent)
		return true
	}
	return false
}

// 新版
// 檢查CROS問題
func (srv *Server) CheckCROSNew(next http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if srv.handleCORS(w, r) {
			return
		}
		next(w, r)
	}
}

// 檢查CROS問題
func (srv *Server) CheckCROS(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if srv.handleCORS(w, r) {
			return
		}
		next.ServeHTTP(w, r)
	})
}

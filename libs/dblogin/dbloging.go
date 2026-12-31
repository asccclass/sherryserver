package DBLoginService

import (
	"crypto/sha256"
	"encoding/hex"
	"net/http"
	"sync"
	"time"

	"github.com/asccclass/sherryserver"
)

type Login struct {
	HashedPassword string
	SessionToken   string
	CSRFToken      string
}

// loginAttempt 是登入失敗計數；達到門檻後鎖定一段時間。
type loginAttempt struct {
	failures int
	resetAt  time.Time
}

type DBLoginService struct {
	Server *SherryServer.Server // Server is the server that this middleware is attached to.
	users  map[string]Login

	// loginLimiter 以「IP + 使用者名稱」為鍵記錄失敗次數（mutex 保護）。
	loginMu      sync.Mutex
	loginLimiter map[string]*loginAttempt
}

const (
	loginMaxFailures = 5
	loginLockWindow  = time.Minute
)

// hashToken 將 token 雜湊（SHA-256）後回傳十六進位字串；
// 伺服器只存雜湊值，明文只存在 cookie/header。
func hashToken(token string) string {
	sum := sha256.Sum256([]byte(token))
	return hex.EncodeToString(sum[:])
}

func (app *DBLoginService) loginBlocked(key string) bool {
	app.loginMu.Lock()
	defer app.loginMu.Unlock()
	att, ok := app.loginLimiter[key]
	if !ok || time.Now().After(att.resetAt) {
		return false
	}
	return att.failures >= loginMaxFailures
}

func (app *DBLoginService) recordLoginFailure(key string) {
	app.loginMu.Lock()
	defer app.loginMu.Unlock()
	att, ok := app.loginLimiter[key]
	if !ok || time.Now().After(att.resetAt) {
		att = &loginAttempt{resetAt: time.Now().Add(loginLockWindow)}
		app.loginLimiter[key] = att
	}
	att.failures++
}

func (app *DBLoginService) clearLoginFailures(key string) {
	app.loginMu.Lock()
	defer app.loginMu.Unlock()
	delete(app.loginLimiter, key)
}

// Router
func (app *DBLoginService) AddRouter(router *http.ServeMux) {
	router.HandleFunc("POST /login/register", app.register)
	router.HandleFunc("POST /login", app.login)
}

// "email,profile"
func NewDBLoginService(server *SherryServer.Server) (*DBLoginService, error) {
	server.Logger.Info("Initial DB Login service ok")
	return &DBLoginService{
		Server:       server,
		users:        make(map[string]Login),
		loginLimiter: make(map[string]*loginAttempt),
	}, nil
}

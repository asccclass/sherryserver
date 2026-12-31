package Ntfy

import (
	"crypto/subtle"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"os"
	"regexp"
	"strings"
	"time"

	SherryServer "github.com/asccclass/sherryserver"
)

type NotifyMessage struct {
	To      string `json:"to"`
	Message string `json:"message"`
	From    string `json:"from"`
}

type Notify struct {
	Server   *SherryServer.Server // Server is the server that this middleware is attached to.
	ClientID string               // ClientID is the application's ID.
}

func (app *Notify) Send(msg *NotifyMessage) {
	// Validate msg.To to prevent SSRF and Path Traversal
	validTopic := regexp.MustCompile(`^[a-zA-Z0-9-_]+$`)
	if !validTopic.MatchString(msg.To) {
		fmt.Println("Invalid topic format")
		return
	}

	// 使用 url.PathEscape 確保輸入被當作單一路徑節點處理，避免掃描工具誤判
	safePath := url.PathEscape(msg.To)
	targetURL := fmt.Sprintf("https://ntfy.sh/%s", safePath)
	client := &http.Client{Timeout: 10 * time.Second}
	resp, err := client.Post(targetURL, "text/plain", strings.NewReader(msg.Message))
	if err != nil {
		fmt.Println("ntfy send error:", err)
		return
	}
	defer resp.Body.Close()
	_, _ = io.Copy(io.Discard, resp.Body)
}

// authorized 檢查 NTFY_AUTH_TOKEN（Authorization: Bearer 或 ?token=）；
// 未設定時一律拒絕（fail-closed）。
func (app *Notify) authorized(r *http.Request) bool {
	expected := os.Getenv("NTFY_AUTH_TOKEN")
	if expected == "" {
		return false
	}
	provided := ""
	if h := r.Header.Get("Authorization"); strings.HasPrefix(h, "Bearer ") {
		provided = strings.TrimSpace(strings.TrimPrefix(h, "Bearer "))
	}
	if provided == "" {
		provided = r.URL.Query().Get("token")
	}
	return provided != "" && subtle.ConstantTimeCompare([]byte(provided), []byte(expected)) == 1
}

func (app *Notify) SendFromWeb(w http.ResponseWriter, r *http.Request) {
	if !app.authorized(r) {
		http.Error(w, "unauthorized", http.StatusUnauthorized)
		return
	}
	defer r.Body.Close()
	b, err := io.ReadAll(http.MaxBytesReader(w, r.Body, 16*1024))
	if err != nil {
		http.Error(w, "request body too large", http.StatusRequestEntityTooLarge)
		return
	}
	var msg NotifyMessage
	if err := json.Unmarshal(b, &msg); err != nil {
		http.Error(w, "invalid JSON", http.StatusBadRequest)
		return
	}
	go app.Send(&msg) // 有疑慮! 怕 func 結束，msg 物件也跟著被摧毀
	w.WriteHeader(http.StatusAccepted)
}

// Router
func (app *Notify) AddRouter(router *http.ServeMux) {
	router.HandleFunc("POST /ntfy/send", app.SendFromWeb)
}

// "email,profile"
func NewNtfy(server *SherryServer.Server) (*Notify, error) {
	return &Notify{
		Server: server,
	}, nil
}

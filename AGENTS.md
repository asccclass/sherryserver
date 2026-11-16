# AGENTS.md — sherryserver

> 給 AI Agent（Claude Code、Codex、Cursor 等）閱讀的專案規則。人類使用說明請見 `README.md`。
> 開始修改前，請先執行「第 0 節」確認文件仍與原始碼一致。

## 0. 開工前必做：核對專案現況

在 repo 根目錄執行，並依輸出更新第 4、5、6 節：

```sh
go version && head -5 go.mod            # 實際 Go 版本與 module path
go doc -all .                           # 根 package 全部公開 API
for d in libs/*/; do echo "== $d"; go doc -all "./$d"; done
grep -rn --include=*.go 'os.Getenv\|Getenv(' . | grep -v _test.go   # 所有環境變數
cat makefile                            # 專案既有建置指令
ls docs examples
```

若輸出與本文件不一致，先更新第 3、4、5、6 節。

## 1. 專案定位

- 以 Go 標準庫 `net/http` 為基礎的 HTTP Server 套件，供其他專案 import 使用（library，不是獨立應用）。
- 根套件與多數模組使用 Go 1.22+ 的 `http.ServeMux` 模式語法，例如 `"GET /api/notes/{id}"`；`libs/opa` 尚保留既有 `gorilla/mux` 相容介面，新程式不可再引入 gorilla 路由。
- 提供：Server 建立與啟動、靜態檔案服務、CORS／跨來源處理、TLS（固定憑證與 autocert 自動憑證）、`libs/` 下的可選模組（例如 `dblogin`）。
- Module path：`github.com/asccclass/sherryserver`（大小寫須與 `go.mod` 的 `module` 行完全一致）

## 2. 環境與驗證指令

- Go 版本以 `go.mod` 為準，目前為 Go 1.27.4。
- 每次修改後 MUST 全部通過：

```sh
gofmt -l .          # 必須沒有輸出
go build ./...
go vet ./...
go test ./...
```

- `examples/youtube-live-chat/` 是獨立可執行範例，修改該目錄後另外執行：

```sh
cd examples/youtube-live-chat && go build ./... && go test ./...
```

## 3. 目錄結構

| 路徑 | 職責 | 備註 |
|---|---|---|
| `server.go` | Server 建立與啟動 | 公開 API，改動需保持相容 |
| `staticfileserver.go` | 靜態檔案路由（`StaticFileServer`） | |
| `cros.go` / `croswords.go` | 跨來源（CORS）處理 | `cros.go` 提供 middleware；`croswords.go` 以 Aho-Corasick 儲存與比對允許清單 |
| `customerwriter.go` | 自訂 ResponseWriter | 包裝既有 writer，並在底層支援時保留 `http.Flusher` |
| `tlsconfig.go` / `*_test.go` | TLS 與 autocert 設定 | 有測試，改動必須同步更新測試 |
| `libs/` | 可選功能模組（例如 `libs/dblogin`） | 新功能一律放這裡 |
| `examples/` | 可執行範例，各有自己的 README | 不可被根 package import |
| `docs/` | 設計文件（`tsl.md`、`websocket.md`） | 行為變更時同步更新 |

## 4. 公開 API

| 符號 | 簽章／型別 | 說明 |
|---|---|---|
| `NewServer` | `func NewServer(listenAddr, documentRoot, templatePath string) (*Server, error)` | 載入 `envfile`（系統環境變數優先）並建立 server |
| `Server` | `type Server struct` | 公開欄位含 `SystemName`、`Logger *zap.Logger`、`Server *http.Server`、CORS 清單、session 與內建服務 |
| `(*Server).Start` | `func (app *Server) Start()` | 依 TLS 設定啟動 HTTP 或 HTTPS，並處理 graceful shutdown |
| `(*Server).CheckCROS` | `func (srv *Server) CheckCROS(next http.Handler) http.Handler` | CORS middleware |
| `(*Server).CheckCROSNew` | `func (srv *Server) CheckCROSNew(next http.HandlerFunc) http.HandlerFunc` | `http.HandlerFunc` 版本的 CORS middleware |
| `StaticFileServer` | `type StaticFileServer struct { StaticPath, IndexPath string }` | 靜態檔案 handler |
| `(*StaticFileServer).AddRouter` | `func (app *StaticFileServer) AddRouter(router *http.ServeMux)` | 將靜態檔案路由加入 mux |
| `StaticFileServer.FixPrefix` | `func (h StaticFileServer) FixPrefix(prefix string) string` | 正規化 URL prefix |
| `StaticFileServer.GetHeader` | `func (h StaticFileServer) GetHeader(r *http.Request, data interface{})` | 依 struct tag 將 request header 寫入結構 |
| `StaticFileServer.ServeHTTP` | `func (h StaticFileServer) ServeHTTP(w http.ResponseWriter, r *http.Request)` | 實作 `http.Handler` |
| `AhoCorasick` / `TrieNode` | 公開型別 | 允許清單的多模式比對結構；建構與操作方法為 `NewAhoCorasick`、`AddPattern(s)`、`Search`、`GetPattern` |
| `HttpWriter` / `HttpWriterFlusher` | 公開型別 | 包裝 `http.ResponseWriter` 並保留可用的 `http.Flusher`；由 `NewHttpWriter` 建立 |
| `Register_Header` | 公開結構 | `GetHeader` 的 header tag 範例結構 |
| `libs/dblogin` | `func NewDBLoginService(*Server) (*DBLoginService, error)` | 資料庫登入服務，透過 `AddRouter(*http.ServeMux)` 註冊路由 |

## 5. 環境變數

來源優先序：系統環境變數 > `envfile`。修改後須重啟。

| 名稱 | 必填 | 預設 | 說明 |
|---|---|---|---|
| `PORT` | 否 | `80`（範例 main.go 內） | listen port |
| `DocumentRoot` | 否 | `www/html`（範例 main.go 內） | 靜態檔根目錄 |
| `TemplateRoot` | 否 | `www/template`（範例 main.go 內） | 模板根目錄 |
| `SessionCookieAuthKey` | 是（範例要求） | — | Cookie 簽章金鑰，至少 32 bytes 隨機值 |
| `SessionCookieEncryptionKey` | 否 | — | 若設定，長度必須剛好 16、24 或 32 bytes |
| `OriginAllowList` | 否 | 空清單 | `server.go`；允許來源，以 `;` 分隔 |
| `AllowMethods` | 否 | 空清單 | `server.go`；允許方法，以 `;` 分隔，如 `POST;GET;DELETE;PUT` |
| `TLSAutoEnabled` | 否 | `false` | 是否啟用自動 TLS |
| `TLSAutoDomains` | 自動 TLS 時必填 | — | 以 `,` 分隔；不支援萬用字元 |
| `TLSAutoCacheDir` | 自動 TLS 時必填 | — | 快取含私鑰，需持久化與限制權限 |
| `TLSAutoAcceptTOS` | 自動 TLS 時必填 | — | 同意 ACME CA 條款後設為 `true` |
| `TLSAutoEmail` | 否 | — | |
| `TLSAutoDirectoryURL` | 否 | 正式 CA | 首次部署建議先用 staging |
| `sslCertification` / `sslKeyfile` | 固定憑證 HTTPS 時，兩者皆必填 | — | 只給其中一個會退回 HTTP |
| `SystemName` | 否 | 空字串 | `server.go`；服務名稱 |
| `TemplateRoot` | `libs/pages` 啟用時必填 | 範例為 `www/template` | `libs/pages/pages.go`；模板目錄 |
| `EndPoint`, `ClientID`, `ClientSecret`, `RedirectUri`, `Scope`, `TokenUrl`, `UserUrl`, `JwtKey` | `libs/oauth` 啟用時皆必填 | — | `libs/oauth/oauth.go` |
| `OPAFile`, `OPAJWTSecret` | `libs/opa` 啟用時皆必填 | — | `libs/opa/opa.go` |
| `SSEServerURL` | 否 | 空字串 | `libs/errorexecuter`；未設定時略過 SSE 通知 |
| `ErrorLineNotifyToken` | 否 | 原始碼內既有相容預設值 | `libs/errorexecuter`；部署時應明確設定，後續宜移除舊預設值 |
| `ErrorLineNotifyURL` | 否 | `https://notify-api.line.me/api/notify` | `libs/errorexecuter` |
| `ActionScriptURL` | 否 | 空字串 | `libs/errorexecuter` |
| `ServerURL` | 否 | `http://localhost:8080` | `libs/mail/config.go` |
| `mailHost`, `smtpPort`, `smtpEmail`, `smtpPassword` | 否 | `smtp.gmail.com`、`587`、空字串、空字串 | `libs/mail/config.go`；沒有 `smtp_accounts.json` 帳號時使用 |
| `EXTERNAL_WS_URL`, `EXTERNAL_WS_ALLOWED_HOSTS`, `YOUTUBE_API_KEY`, `YOUTUBE_VIDEO_ID` | youtube-live-chat 範例依功能而定 | — | `examples/youtube-live-chat/main.go` |
| `PORT`, `DocumentRoot`, `TemplateRoot` | 否 | `8080`、`www/html`、`www/template` | youtube-live-chat 範例 |

`DBMSType`、`DBSERVER`、`DBNAME`、`DBLOGIN`、`DBPASSWORD`、`DBPath`、`QRCodePath`、`TempRoot`、`datafiles`、`socketiologfile` 只存在舊文件範例，目前沒有 Go 原始碼讀取。

TLS 行為的完整規格以 `docs/tsl.md` 為準。重點限制：
- 自動模式與任一固定憑證路徑同時設定，必須拒絕啟動。
- 自動 TLS 設定錯誤，**不可**降級為 HTTP。
- 只接受 `TLSAutoDomains` 列出的 SNI；使用 TLS-ALPN-01，不開 port 80、不做 HTTP 轉址。
- 預設最低 TLS 1.2；自訂 `TLSConfig` 的規則見 `docs/tsl.md`。

## 6. 最小可執行範例

在使用此套件的應用程式中（兩個檔案都在 `package main`）：

```go
// main.go
package main

import (
	"fmt"
	"os"

	"github.com/joho/godotenv"
	SherryServer "github.com/asccclass/sherryserver"
)

func main() {
	if err := godotenv.Load("envfile"); err != nil {
		fmt.Println(err.Error())
		return
	}
	port := os.Getenv("PORT")
	if port == "" {
		port = "80"
	}
	documentRoot := os.Getenv("DocumentRoot")
	if documentRoot == "" {
		documentRoot = "www/html"
	}
	templateRoot := os.Getenv("TemplateRoot")
	if templateRoot == "" {
		templateRoot = "www/template"
	}

	srv, err := SherryServer.NewServer(":"+port, documentRoot, templateRoot)
	if err != nil {
		panic(err)
	}
	router := NewRouter(srv, documentRoot)
	if router == nil {
		fmt.Println("router is nil")
		return
	}
	srv.Server.Handler = router
	srv.Start()
}
```

```go
// router.go
package main

import (
	"net/http"

	SherryServer "github.com/asccclass/sherryserver"
)

func NewRouter(srv *SherryServer.Server, documentRoot string) *http.ServeMux {
	router := http.NewServeMux()

	staticfileserver := SherryServer.StaticFileServer{StaticPath: documentRoot}
	staticfileserver.AddRouter(router)

	// router.HandleFunc("GET /api/notes", GetAll)
	// router.HandleFunc("POST /api/notes", Post)
	return router
}
```

## 7. 規則

### MUST
- 路由使用標準 `http.ServeMux` 與 Go 1.22 模式語法（`"METHOD /path/{param}"`）。
- 新功能放在 `libs/<name>/`，package 名稱與目錄同名，並提供 `AddRouter(*http.ServeMux)` 以對齊 `dblogin` 的用法。
- 錯誤以 `fmt.Errorf("...: %w", err)` 包裝後回傳，不要在 library 內 `panic` 或 `os.Exit`。
- 不改動既有公開函式與型別的簽章；必要時新增函式，保留舊函式。
- 修改 TLS 相關行為時，同步更新 `tlsconfig_test.go`、`tls_acme_test.go` 與 `docs/tsl.md`。
- 新增環境變數時，同步更新本文件第 5 節與 `README.md` 的設定表。
- 文件、註解與範例使用繁體中文。

### MUST NOT
- 引入 gorilla/*、gin、echo、chi 等第三方路由或 Web 框架。
- 提交真實密碼、金鑰、API key、憑證，範例一律使用 placeholder（例如 `replace-with-...`）。
- 在範例或文件寫入環境專屬路徑（例如 `/home/runner/work/...`），使用相對路徑。
- 讓自動 TLS 在設定錯誤時退回 HTTP。
- 讓 `examples/` 的程式碼被根 package 依賴。
- 手動編輯 `go.sum`；依賴變更用 `go get` 與 `go mod tidy`。

## 8. 任務配方

### 新增一個 libs 模組
1. 建立 `libs/<name>/<name>.go`，`package <name>`。
2. 參照 `libs/dblogin`，實作 `New<Name>(srv *SherryServer.Server) (*<Name>, error)`，並使用 `github.com/asccclass/sherryserver` import path。
3. 實作 `(*<Name>) AddRouter(router *http.ServeMux)`，路由用 Go 1.22 模式語法。
4. 補 `libs/<name>/<name>_test.go`，可用 `httptest`。
5. 在 `README.md` 的「內建功能」加一行說明與連結。
6. 執行第 2 節全部驗證指令。

### 新增環境變數
1. 在讀取處提供預設值，並於缺少必要值時回傳明確錯誤。
2. 更新第 5 節表格與 `README.md` 設定表。
3. 若屬 TLS，更新 `docs/tsl.md`。

### 修改 TLS 行為
1. 先讀 `docs/tsl.md` 的設計與測試對照。
2. 修改 `tlsconfig.go`。
3. 補或改測試，確認「設定衝突時拒絕啟動」與「不降級 HTTP」仍成立。
4. 同步更新 `docs/tsl.md`。

## 9. 完成定義

- [ ] `gofmt -l .` 無輸出，`go build ./...`、`go vet ./...`、`go test ./...` 全數通過
- [ ] 沒有新增外部依賴，或已在說明中列出理由
- [ ] 公開 API 簽章沒有破壞性變更
- [ ] 文件（本檔、`README.md`、`docs/`）已同步
- [ ] 沒有任何祕密資訊或環境專屬路徑被提交

## 10. 已知待整理事項（給維護者）

- repo 根目錄的 `isms.ognore` 疑似檔名筆誤（可能應為 `.ignore` 類檔案）。
- 已加入 MIT LICENSE，pkg.go.dev 才會顯示 API 文件。

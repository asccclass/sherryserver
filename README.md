# sherryserver

以 Go 標準庫 `net/http` 為基礎的 HTTP Server 套件，用來快速建立 Web 服務。根套件路由使用 Go 1.22 之後內建的 `http.ServeMux` 模式語法；`libs/opa` 尚保留既有 `gorilla/mux` 相容介面。

> 使用 AI Agent 開發或修改本專案時，請先閱讀 [AGENTS.md](./AGENTS.md)。

## 功能

- Server 建立與啟動（HTTP、固定憑證 HTTPS、自動 TLS 憑證）
- 靜態檔案服務（`StaticFileServer`）
- 跨來源保護，可搭配 [`http.CrossOriginProtection`](https://pkg.go.dev/net/http#CrossOriginProtection)
- 內建模組：資料庫登入服務（`libs/dblogin`）、[WebSocket](./docs/websocket.md)

## 需求

- Go 1.27.5 以上（以 `go.mod` 為準）

## 安裝

```sh
go get github.com/asccclass/sherryserver
```

## 標準建立方式

新建引用本套件的應用時，除非使用者明確指定其他架構，**必須使用 server.go、router.go、envfile**。
兩個 Go 檔同屬 package main；唯一的 func main() 放在 server.go，路由集中在 router.go。
不得自行改成 main.go、合併入口與路由或改用其他 Web 框架。既有應用僅依使用者要求調整。

可執行來源：[examples/basic](./examples/basic/README.md)。完整規範：[下游應用程式規範](./docs/application-conventions.md)。
新應用一併複製範例的 AGENTS.md、CLAUDE.md 與 .gitignore；go get 不會自動載入依賴套件的 AI 指引。
套件根目錄的 server.go 是 library 實作，與下游應用的同名入口檔不同。

## 快速開始

```text
myapp/
├── go.mod
├── server.go
├── router.go
├── envfile             # 本機設定，不提交
├── envfile.example     # 可提交的無機密樣板
├── AGENTS.md
├── CLAUDE.md
├── .gitignore
└── www/html/index.html
```

### `envfile`

將標準範例 envfile.example 複製成 envfile，再自行產生 Cookie 簽章金鑰。
產生金鑰與建立獨立 Go module 的步驟見 [範例 README](./examples/basic/README.md)。

```dotenv
# 複製成 envfile；實際設定只留本機，不提交。
SystemName=MyApp
PORT=8080
DocumentRoot=www/html
TemplateRoot=www/template
# 必填：自行產生至少 32 bytes 隨機金鑰，見 README.md。
SessionCookieAuthKey=
# 必填：長度必須剛好 16、24 或 32 bytes（用於加密 session cookie）。
# SessionCookieEncryptionKey=
OriginAllowList=http://localhost:8080
AllowMethods=POST;GET;DELETE;PUT
TLSAutoEnabled=false
```

### `server.go`

```go
package main

import (
	"log"
	"os"

	SherryServer "github.com/asccclass/sherryserver"
	"github.com/joho/godotenv"
)

func main() {
	// 先載入設定，再決定傳給 NewServer 的連接埠與目錄；系統環境變數優先。
	if err := godotenv.Load("envfile"); err != nil {
		log.Fatal(err)
	}
	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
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
		log.Fatal(err)
	}
	router := NewRouter(srv, documentRoot)
	srv.Server.Handler = router // 若要自訂跨來源保護，可在此包裝 handler
	srv.Start()
}
```

### `router.go`

```go
package main

import (
	"net/http"

	SherryServer "github.com/asccclass/sherryserver"
)

func NewRouter(srv *SherryServer.Server, documentRoot string) *http.ServeMux {
	router := http.NewServeMux()
	router.HandleFunc("GET /healthz", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/plain; charset=utf-8")
		_, _ = w.Write([]byte("ok\n"))
	})

	// 靜態資源（CSS、圖片、文件）
	staticfileserver := SherryServer.StaticFileServer{StaticPath: documentRoot}
	staticfileserver.AddRouter(router)

	// API 與頁面路由（Go 1.22 模式語法）
	// router.HandleFunc("GET /api/notes", GetAll)
	// router.HandleFunc("POST /api/notes", Post)
	// router.HandleFunc("GET /", HomeTemplate)
	return router
}
```

若採用 server-side template 加 HTMX，/ 由應用路由輸出模板頁面，StaticFileServer 負責靜態資源。

### 執行

在應用目錄執行，才能讀取 envfile 與 www/html；不要只執行 go run server.go。

```sh
go run .
```

## 設定（環境變數）

入口先載入 `envfile`，再讀取連接埠與目錄並傳給 `NewServer()`；建構函式也會載入該檔。即使設定全部來自系統環境，仍須存在磁碟上的 `envfile`。**系統環境變數優先於檔案**，修改後須重新啟動。

| 名稱 | 必填 | 預設 | 說明 |
|---|---|---|---|
| `PORT` | 否 | `8080`（標準範例 server.go 內） | listen port |
| `DocumentRoot` | 否 | `www/html`（標準範例 server.go 內） | 靜態檔案目錄 |
| `TemplateRoot` | 否 | `www/template`（標準範例 server.go 內） | 模板目錄 |
| `SessionCookieAuthKey` | 是 | — | Cookie 簽章金鑰，至少 32 bytes 隨機值 |
| `SessionCookieEncryptionKey` | 是 | — | Cookie 加密金鑰，長度須為 16、24 或 32 bytes |
| `OriginAllowList` | 否 | 空清單 | 允許的來源，以 `;` 分隔 |
| `AllowMethods` | 否 | 空清單 | 允許的 HTTP 方法，以 `;` 分隔 |
| `TLSAutoEnabled` | 否 | `false` | 是否啟用自動 TLS |
| `TLSAutoDomains` | 自動 TLS 時 | — | 網域清單，以 `,` 分隔 |
| `TLSAutoCacheDir` | 自動 TLS 時 | — | 憑證與 ACME 帳號快取目錄 |
| `TLSAutoAcceptTOS` | 自動 TLS 時 | — | 同意 ACME CA 服務條款後設為 `true` |
| `TLSAutoEmail` | 否 | — | ACME 帳號 Email |
| `TLSAutoDirectoryURL` | 否 | 正式 CA | ACME directory URL |
| `sslCertification`、`sslKeyfile` | 固定憑證時，兩者皆必填 | — | 憑證與私鑰路徑 |
| `ErrorLineNotifyToken` | 使用 `NewErrorExecuter` 時必填 | — | 未設定時 `NewServer` 建立的 `Server.Error` 為 `nil` |
| `SOCKETIO_AUTH_TOKEN` | `libs/socketio` 啟用時 | — | 未設定時所有 socketio 請求皆拒絕；以 `Authorization: Bearer` 或 `?token=` 驗證 |
| `NTFY_AUTH_TOKEN` | `libs/ntfy` 啟用時 | — | 未設定時 `POST /ntfy/send` 皆回 401；以 `Authorization: Bearer` 或 `?token=` 驗證 |

`ServerURL` 由 `libs/mail` 使用，預設為 `http://localhost:8080`。舊文件曾列出的 `DBMSType`、`DBSERVER`、`DBNAME`、`DBLOGIN`、`DBPASSWORD`、`DBPath`、`TempRoot`、`QRCodePath`、`datafiles`、`socketiologfile` 目前沒有 Go 原始碼讀取；若應用程式自行使用，請由應用程式負責驗證。

## HTTPS 與自動 TLS 憑證

預設關閉自動 TLS；`NewServer()` 與 `Start()` 的呼叫方式不變。

| 模式 | 設定 |
|---|---|
| HTTP | `TLSAutoEnabled=false`，兩個固定憑證變數皆留空 |
| 固定憑證 HTTPS | `TLSAutoEnabled=false`，提供 `sslCertification` 與 `sslKeyfile` |
| 自動取得與續期 HTTPS | `TLSAutoEnabled=true`，填妥自動 TLS 設定，並移除兩個固定憑證變數 |

固定憑證：

```
TLSAutoEnabled=false
sslCertification=/app/certs/fullchain.pem
sslKeyfile=/app/certs/privkey.pem
```

自動 TLS（以自己的網域取代範例值）：

```
PORT=443
TLSAutoEnabled=true
TLSAutoDomains=example.com,www.example.com
TLSAutoCacheDir=/app/data/autocert
TLSAutoEmail=admin@example.com
# 閱讀並同意所選 ACME CA 的服務條款後設為 true
TLSAutoAcceptTOS=true
# 首次部署使用 staging，驗收後移除此行切換正式 CA
TLSAutoDirectoryURL=https://acme-staging-v02.api.letsencrypt.org/directory
```

行為與限制：

- 透過 `autocert.Manager` 取得、快取並續期憑證，續期後不需重啟。
- 只接受 `TLSAutoDomains` 列出的 SNI；不支援萬用字元憑證。
- 自動模式與任一固定憑證路徑同時設定會拒絕啟動；設定錯誤不會降級至 HTTP。
- 使用 TLS-ALPN-01：公開網域 DNS 須導向本服務，外部 TCP 443 的 TLS 握手須直接送達程式。不需開 port 80，也不提供 HTTP 自動轉址。
- 若反向代理已終止 TLS，請關閉本功能，由代理管理憑證；L4 TCP passthrough 須保留 SNI 與 ACME ALPN。
- 快取目錄含私鑰與 ACME 帳號，須持久化並限制存取權限。
- 呼叫端可在 `Start()` 前設定 `srv.Server.TLSConfig`；預設最低 TLS 1.2。

完整設計、權限、續期失敗行為、Docker 部署與 staging 驗收步驟見 [docs/tsl.md](./docs/tsl.md)。

### Docker 部署

```dockerfile
FROM alpine

WORKDIR /app
COPY ./app /app
ENTRYPOINT ["/app/app"]
```

自動 TLS 搭配 Docker，內部服務設定 `PORT=8443`：

```sh
docker volume create sherry-autocert
docker run --name sherryserver -p 443:8443 --env-file ./envfile \
  --mount type=bind,source="$(pwd)/envfile",target=/app/envfile,readonly \
  --mount type=volume,source=sherry-autocert,target=/app/data \
  your-sherryserver-image
```

## 內建模組

### DB Login Service

```go
import DBLoginService "github.com/asccclass/sherryserver/libs/dblogin"

loginService, err := DBLoginService.NewDBLoginService(srv)
if err == nil {
	loginService.AddRouter(router)
}
```

### WebSocket

見 [docs/websocket.md](./docs/websocket.md)。

### 記錄錯誤

`srv.Logger` 的型別是 `*zap.Logger`；使用欄位時需 import `go.uber.org/zap`：

```go
srv.Logger.Info("Server stopped")
srv.Logger.Fatal(err.Error(), zap.String("addr", srv.Server.Addr))
```

### 寄送 Email（SMTP，含內嵌圖片）

```go
func main() {
	app, _ := NewSMTPMail()

	// 讀取要內嵌的圖片
	img := "logo_v2.png"
	images, err := app.AddImages(img, []Image{})
	if err != nil {
		fmt.Println(err.Error())
		return
	}

	subject := "【活動提醒及入場 QR Code】114 年度國中會考趨勢分析與複習策略專題講座入場通知"
	body := fmt.Sprintf(`
		<!DOCTYPE html>
		<html>
			<body>
			<p>%s，您好<br /><br />感謝您報名參加 114 年度國中會考趨勢分析與複習策略專題講座。以下為本次活動相關訊息供您參考。<br /><br />活動時間：2 月 22 日（星期六）13:00～17:50<br />活動地點：中正國中活動中心（臺北市中正區愛國東路 158 號）<br /><br />注意事項：<br />
			1. 會議室內禁止錄影音與飲食。<br />
			2. 報到時請出示下方 QR Code，供主辦方確認後入場。<br />
			3. 附近較難停車，請提早 10 分鐘到場並盡量使用大眾交通工具。<br /><br />
			下方為您專屬的報到 QR Code：</p>
			<img src="cid:image-0" alt="內嵌圖片">
			<p>請您於規定時間內出席。<br /><br />
			敬祝 平安順心</p>
			<p>臺北市國中學生家長會聯合會敬上</p>
			</body>
		</html>
	`, "Jii 哥")

	boundary := "boundary_" + fmt.Sprintf("%d", os.Getpid()) // 動態生成 boundary

	// 完整的 MIME 訊息
	var msg bytes.Buffer
	msg.WriteString(fmt.Sprintf("To: %s\r\n", app.From))
	msg.WriteString(fmt.Sprintf("Subject: %s\r\n", subject))
	msg.WriteString("MIME-Version: 1.0\r\n")
	msg.WriteString(fmt.Sprintf("Content-Type: multipart/related; boundary=%s\r\n", boundary))
	msg.WriteString("\r\n")

	// HTML 部分
	msg.WriteString(fmt.Sprintf("--%s\r\n", boundary))
	msg.WriteString("Content-Type: text/html; charset=UTF-8\r\n")
	msg.WriteString("\r\n")
	msg.WriteString(body)
	msg.WriteString("\r\n")

	// 圖片部分：動態添加每張圖片
	for _, img := range images {
		msg.WriteString(fmt.Sprintf("--%s\r\n", boundary))
		msg.WriteString(fmt.Sprintf("Content-Type: %s\r\n", img.ContentType))
		msg.WriteString("Content-Transfer-Encoding: base64\r\n")
		msg.WriteString(fmt.Sprintf("Content-ID: <%s>\r\n", img.ContentID))
		msg.WriteString("\r\n")
		msg.WriteString(img.Data)
		msg.WriteString("\r\n")
	}

	// MIME 結束
	msg.WriteString(fmt.Sprintf("--%s--\r\n", boundary))
	// SMTP 認證
	if err := app.Send(app.From, msg, true); err != nil {
		fmt.Println("send error:", err.Error())
		return
	}
	fmt.Println("send success")
}
```

## 範例

- [examples/basic](./examples/basic/README.md)：新建應用的標準來源。YouTube 範例保留既有整合架構，定位為功能示範。

- [examples/youtube-live-chat](./examples/youtube-live-chat/README.md)：Web UI 輸入 `videoId` 與 `apiKey`，輪詢 YouTube Data API v3 取得直播留言，分句後經 WebSocket 轉送至外部 server，並在 UI 顯示 sent、status、error、external 事件。

```sh
cd examples/youtube-live-chat
cp .env.example envfile
# 編輯 envfile：至少填入 SessionCookieAuthKey、YOUTUBE_API_KEY、EXTERNAL_WS_URL
go run .
```

## 開發

```sh
gofmt -l .
go build ./...
go vet ./...
go test ./...
```

目錄結構與貢獻規則見 [AGENTS.md](./AGENTS.md)。

## 授權

以 [MIT License](./LICENSE) 授權。

## 參考資料

- https://github.com/EsotericTech/chatapp/tree/main
- https://www.alexedwards.net/blog/preventing-csrf-in-go#summary

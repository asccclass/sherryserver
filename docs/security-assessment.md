# sherryserver OWASP 資安掃描報告（僅掃描，未修改程式碼）

- 掃描對象：`github.com/asccclass/sherryserver`（Go 1.27.5，`go.mod` 為準）
- 標準：OWASP Top 10（2021）+ OWASP ASVS / Cheat Sheets 概念；CWE 僅作輔助分類
- 範圍：根 package、`libs/*`、`examples/*`、`go.mod`、`.gitignore`、已追蹤檔案
- 基線（本回合已執行）：`go build ./...` 通過；`go test ./...` 全部通過（根 package 約 60 秒）
- 工具限制：本機未安裝 `govulncheck`、`gosec`、`semgrep`、`trivy`，故依賴 CVE 掃描（SEC-15）**未完成**，不得宣稱「無已知 CVE」。
- 本報告不重複完整祕密值；凡涉及真實祕密只標示位置與處置。

---

## 1. 優先排序總覽（依嚴重程度 × 優先程度）

| ID | 嚴重程度 | 優先 | OWASP | 問題 | 檔案 |
|---|---|---|---|---|---|
| SEC-01 | **Critical** | P0 | A02 / A05 | 已追蹤的 `libs/mail/envfile` 含真實 SMTP 密碼 | `libs/mail/envfile`、`.gitignore` |
| SEC-02 | **Critical** | P0 | A02 | 通知出站 TLS 全部 `InsecureSkipVerify`；LINE token 硬編碼預設值 | `libs/errorexecuter/errorexecuter.go:50,77,104,134` |
| SEC-03 | High | P1 | A05 / A01 | CORS 子字串比對、方法檢查用錯結構、`GetPattern` 永遠空、無 preflight | `cros.go`、`croswords.go` |
| SEC-04 | High | P1 | A01 / A07 | OPA JWT 無 `exp`；`ClientSecret` 從未驗證；`iss` 未消毒即拼路徑 | `libs/opa/*` |
| SEC-05 | High | P1 | A02 / A07 | Session 加密金鑰可省略 → cookie 只簽署、不加密，內容可讀 | `server.go:61-80` |
| SEC-06 | High | P1 | A01 / A04 | WebSocket 廣播未驗證身分、無限 `ReadAll`、持鎖阻塞 | `libs/socketio/socketio.go:50-57,114-121` |
| SEC-07 | High | P1 | A07 / A02 | OAuth `client_secret` 走 GET；`UrlFetch` 無 timeout、無上限；印出全部 Header | `libs/oauth/fisa.go:50-79`、`oauth.go:112-115` |
| SEC-08 | High | P1 | A05 | 只給其中一個 TLS 憑證路徑 → 明文 HTTP（fail-open） | `tlsconfig.go:164-171,234-243` |
| SEC-09 | Medium | P2 | A03 / A04 | 頁面路徑未消毒、陣列索引 panic、每次請求全目錄 `Walk` | `libs/pages/*` |
| SEC-10 | Medium | P2 | A05 / A01 | `StaticFileServer.ServeHTTP` 不回應檔案、寫入全域 mux、洩漏 `err.Error()` | `staticfileserver.go:60-84` |
| SEC-11 | Medium | P2 | A05 | Calendar `Access-Control-Allow-Origin: *`；忽略傳入 mux，寫全域 | `libs/calendar/calendar.go:111,149` |
| SEC-12 | Medium | P2 | A05 / A09 | 錯誤回應 `*` CORS + 未 escape 的 JSON；`Error2SSE` 變數遮蔽使 env 回退失效 | `libs/errorexecuter/errorexecuter.go:22-27,39-44` |
| SEC-13 | Medium | P2 | A10 / A04 | `ntfy` 未驗證身分、無限 `ReadAll`、可被濫用發送通知 | `libs/ntfy/ntfy.go:44-61` |
| SEC-14 | Medium | P2 | A07 | 登入無速率限制/鎖定；`Authorize` 用 `!=` 比對 token；session token 明文存於記憶體 | `libs/dblogin/*` |
| SEC-15 | Medium | P2 | A06 | 依賴漏洞掃描未執行；`gorilla/mux` 仍留於 `libs/opa` | `go.mod`、`libs/opa/opa.go:13,41` |
| SEC-16 | Low–Medium | P3 | A09 | 敏感 Header/錯誤細節印到 stdout；多處 `err.Error()` 直接回給客戶端 | 多處 |

---

## 2. 已確認的正面控制（不要在改善時回退）

- TLS：`tlsconfig.go` 預設 `MinVersion = TLS 1.2`；自動 TLS 與固定憑證衝突時拒絕啟動；`TLSAutoCacheDir` 做 0700 寫入檢查。
- Session 金鑰：`server.go:61-80` 要求 `SessionCookieAuthKey` ≥ 32 bytes、拒絕舊公開預設值；加密金鑰若設定必須 16/24/32 bytes。
- 登入密碼：`libs/dblogin` 用 bcrypt cost 14；`generateToken` 用 `crypto/rand` 32 bytes；`session_token` cookie 為 `HttpOnly + Secure + SameSite=Strict`。
- `libs/ntfy` 的 topic 已用 `^[a-zA-Z0-9-_]+$` + `url.PathEscape`（SSRF/穿越防護正確）。
- YouTube 範例：`validateExternalWSURL` 檢查 scheme 與 host allowlist；`app.js` 用 `textContent`（無 XSS）；YouTube client timeout 15s。
- `libs/pages` 使用 `html/template`（HTML 上下文自動 escape）。

---

## 3. 逐項發現：改善計畫、驗收程式、改善目標

### SEC-01 Critical / P0 — 已追蹤的真實 SMTP 密碼
**證據**：`git ls-files` 顯示 `libs/mail/envfile` 已被追蹤；`.gitignore` 只忽略根目錄 `envfile`。檔案含 `smtpEmail` 與 `smtpPassword`（本報告不重複值）。
**影響**：任何取得 repo 者可直接使用該帳號寄信；即使之後刪除檔案，歷史仍可還原。
**改善計畫**：
1. 立即在 Gmail 撤銷/輪換該 App Password，確認是否被濫用。
2. 從追蹤中移除 `libs/mail/envfile`，改用 `libs/mail/envfile.example`（placeholder）；`.gitignore` 增加 `libs/mail/envfile` 與 `**/envfile`（保留 `*.example`）。
3. 用 `git filter-repo` / BFG 清除歷史後 force-push，並通知所有 clone 者重新 clone。
4. CI 加 `gitleaks`（或 `git grep` 檢查）阻擋祕密提交。
**驗收程式**（掃描/CI 檢查，非應用程式碼）：
```sh
git ls-files | grep -E '(^|/)envfile$'   # 必須無輸出
git log --all -p -- libs/mail/envfile | grep -i smtpPassword  # 歷史清除後必須無輸出
gitleaks detect --no-git       # 必須 0 findings
```
**改善目標**：repo（含歷史）中零真實祕密；舊密碼已撤銷；新部署只能從本機 envfile / 環境變數讀取。

### SEC-02 Critical / P0 — 通知出站 `InsecureSkipVerify` + 硬編碼 LINE token
**證據**：`errorexecuter.go:50,77,104` 三處出站 client 皆 `TLSClientConfig: &tls.Config{InsecureSkipVerify: true}`；`:134` 在 env 缺失時使用硬編碼預設 token（本報告不重複值）。
**影響**：中間人可竊改/攔截錯誤通知（含 Bearer token 流量）；硬編碼 token 隨程式碼公開。
**改善計畫**：移除三處 `InsecureSkipVerify`（改用系統 CA / `tls.Config{MinVersion: TLS1.2}`）；`NewErrorExecuter` 在 token 為空時回傳錯誤，不得預設；URL 只允許 `https://`；保留既有 10 秒 timeout。
**驗收程式**：
```go
// TestNewErrorExecuterRequiresToken：清空 ErrorLineNotifyToken 後呼叫 NewErrorExecuter，
// 預期 err != nil。grep 檢查：
// grep -rn InsecureSkipVerify --include='*.go' . | grep -v _test.go   # 必須無輸出
```
**改善目標**：生產程式碼零 `InsecureSkipVerify`；未設定 token 時啟動失敗而非靜默使用預設值。

### SEC-03 High / P1 — CORS 比對錯誤
**證據**：`cros.go:27,49` 方法檢查呼叫 `srv.OriginAllow.Search(method)`（應為 `MethodAllow`）；`croswords.go:94-108` `Search` 是子字串/多模式比對，允許 `https://example.com` 可匹配 `https://example.com.evil.example`；`GetPattern`（`:84-92`）讀 `root.output`，但 `AddPattern` 只寫葉節點的 output，`root.output` 永遠為 nil，故 `Access-Control-Allow-Methods` 永不輸出。兩函式皆未處理 `OPTIONS` preflight、未設 `Access-Control-Allow-Credentials`。
**影響**：來源繞過（惡意子網域/後綴繞過）或功能完全失效，取決於部署時的允許清單。
**改善計畫**：改為精確相等比對（`map[string]bool` / `url.Parse` 後比 host+origin）；方法檢查改用 `MethodAllow`；preflight 時回 `204` 並回傳允許清單；只在精確命中時回顯 `Origin`；憑證需求才設 `Allow-Credentials`。
**驗收程式**（`httptest` 表格測試）：
```go
// cases: Origin == "https://example.com" → 200 + ACAO == 該 origin
//        Origin == "https://example.com.evil.example" → 無 ACAO
//        Origin == "https://example.com@evil.example" → 無 ACAO
//        OPTIONS + Access-Control-Request-Method: POST → 204 且 Allow-Methods 含 POST
//        方法 "GETX" / "POSTX" → 不得匹配
```
**改善目標**：100% 精確相等命中；preflight 正確；子字串繞過測試全部失敗（即被拒）。

### SEC-04 High / P1 — OPA 認證繞過與路徑穿越
**證據**：`opa.go:46-48` `newToken` 只含 `iss`、`sub`，無 `exp`/`aud`；`parseToken`（`:50-68`）只驗 HS256。`accesstoken.go:43-47` 只比對 `ClientID`/`User`，`ApplicationRecord.ClientSecret`（`:12`）從未驗證，任何持有效（永不過期）token 者皆可換新 token。`rights.go:33` 用 `filepath.Join(app.Path, "rego", system+".rego")`，`system` 來自 JWT `iss` 未消毒；`Join` 經 `Clean` 後 `../../evil.rego` 可脫離 `rego/` 目錄。
**影響**：權限提升/認證繞過；若攻擊者能簽發或取得 token，可載入任意 `.rego` 檔案。
**改善計畫**：`newToken` 加 `exp`（建議 ≤ 15 分鐘）、`aud`；`parseToken` 驗 `exp`、`aud`、`iss` 允許清單；`getAccessTokenFromWeb` 以 `subtle.ConstantTimeCompare` 驗 `ClientSecret`；`system` 只允許 `^[A-Za-z0-9_-]+$`，且用 `filepath.Rel` 確認解析結果仍在 `rego/` 內。
**驗收程式**：
```go
// TestOpaTokenExpires：無 exp / 已過期 token → parseToken 錯誤
// TestAccessTokenRequiresSecret：錯誤 ClientSecret → 401；正確 → 200
// TestCheckRightsRejectsTraversal：iss = "../../evil" → 錯誤且不讀取 rego 外檔案
```
**改善目標**：無 `exp` 的 token 零接受；secret 錯誤率 100% 拒絕；路徑穿越測試全部被拒。

### SEC-05 High / P1 — Session cookie 僅簽署不加密
**證據**：`server.go:73-75` 加密金鑰為空時仍建立 `NewCookieStore([]byte(authKey))`。經核對 `gorilla/securecookie`：單一 key 時 `blockKey = nil`，只做 HMAC 簽署、不做 AES 加密；`libs/oauth` 會把 JWT token 存入 session，cookie 值可被客戶端 base64 解碼讀取。`CookieStore` 預設 `MaxAge = 30 天`、`SameSite=None`、未設 `HttpOnly`（`store.go:56-60`），若有路徑未顯式設定 `Options` 即以預設值存 cookie。
**影響**：session 內容機密性喪失；預設 cookie 屬性放寬。
**改善計畫**：生產環境強制 `SessionCookieEncryptionKey`（32 bytes）或在 `NewServer` 明示「僅簽署」並改存不敏感資料；所有 `Save` 前統一設定 `HttpOnly=true, Secure=true, SameSite=Strict, MaxAge`（建議 ≤ 24 小時）。
**驗收程式**：
```go
// TestSessionCookieEncrypted：以無金鑰解碼 cookie 必須失敗
// TestSessionCookieAttributes：Set-Cookie 必須含 HttpOnly; Secure; SameSite=Strict
```
**改善目標**：預設部署即加密；所有 session cookie 屬性符合上述四項。

### SEC-06 High / P1 — WebSocket 未驗證廣播與無界讀取
**證據**：`socketio.go:114-121` `SendMessageInString` 以未驗證的 `POST /sendsocketmessageinstring` 直接 `ioutil.ReadAll(r.Body)`（無上限）後廣播給所有訂閱者；`:50-57` `BroadCastMessageWs` 持 `subscribersMu` 鎖時 `s.msgs <- message`，緩衝（10）滿時阻塞整個廣播。`Listen`（`:90`）用 `websocket.Accept(w, r, nil)`：`coder/websocket` 預設會驗證瀏覽器 `Origin`（與 `Host` 相同才允許），但無 `Origin` 的非瀏覽器客戶端可直接連入，且無任何身分驗證。
**影響**：未驗證者可向所有連線者注入訊息；大 body 造成記憶體耗盡/廣播死鎖。
**改善計畫**：`SendMessageInString` 加身分驗證（session/JWT）與 `http.MaxBytesReader`（建議 ≤ 64 KiB）；`Listen` 加身分驗證與 `OriginPatterns` 明列；廣播改非阻塞（滿則斷開慢訂閱者），鎖外送出。
**驗收程式**：
```go
// TestSendMessageRequiresAuth：無憑證 POST → 401 且無廣播
// TestSendMessageSizeLimit：超過上限 body → 413
// TestBroadcastSlowSubscriber：慢訂閱者不阻塞其他訂閱者（timeout 內完成）
```
**改善目標**：未驗證廣播 0 次；單一請求記憶體上限固定；慢訂閱者不影響全體。

### SEC-07 High / P1 — OAuth 憑證外洩與無界外部呼叫
**證據**：`fisa.go:50-66` `UrlFetch` 用 `http.Get`（無 timeout）且 `ReadAll` 無上限；`:70-79` `GetFISAAccessToken` 把 `client_secret` 放在 GET query（會進 access log / 歷史）。`oauth.go:112-115` `IsValidJWT` 把所有 Header（含 `Authorization`）`fmt.Printf` 到 stdout。`oauth.go:84` `claims["data"].(map[string]interface{})` 未檢查 type assertion，缺欄位即 panic。`UpdateExpTime`（`:51-62`）的設計意圖是把過期 token 再簽 24 小時；目前 `jwt.Parse` 會先因過期回錯而使該分支不可達，但此「復活過期 token」的設計必須刪除而非保留。
**影響**：secret 落入日誌；外部端點慢/大回應拖垮服務；panic 造成 DoS。
**改善計畫**：token 交換改 POST + `application/x-www-form-urlencoded`，client 以 `http.Client{Timeout}`、`io.LimitReader` 限回應大小（建議 ≤ 1 MiB）；刪除 `IsValidJWT` 的 Header 印出；`GetUserInfoFromJWT` 安全斷言；刪除 `UpdateExpTime` 的延長行為（過期即拒絕）。
**驗收程式**：
```go
// TestUrlFetchTimeout：慢端點超過 timeout → 錯誤且在期限內返回
// TestGetFISAAccessTokenUsesPOST：token 端點收到 POST 且 query 不含 client_secret
// TestGetUserInfoMissingData：claims 無 data → 錯誤，不 panic
```
**改善目標**：`client_secret` 不出現在 URL；外部呼叫有 timeout 與回應上限；零 panic。

### SEC-08 High / P1 — 只給一半 TLS 設定時靜默退回 HTTP
**證據**：`tlsconfig.go:164-171` `mode()` 在 `certFile` 與 `keyFile` 皆非空時才回 `file-tls`，否則回 `http`；`serve()`（`:234-243`）對 `http` 走 `srv.Serve`（明文）。自動模式的衝突檢查存在，但固定憑證只給其中一個時沒有 fail-closed。
**影響**：部署誤設時服務以明文上線，憑證與 session cookie（`Secure`）行為不一致。
**改善計畫**：`tlsSettingsFromEnv` / `newServerTLS` 在「只給其中一個」時回傳錯誤，啟動失敗；維持自動模式衝突檢查。
**驗收程式**：
```go
// TestSingleCertOrKeyFails：只設 sslCertification 或只設 sslKeyfile → NewServer / prepareTLS 錯誤
// TestBothSetUsesTLS：兩者皆設 → mode() == "file-tls"
```
**改善目標**：不完整 TLS 設定 100% 拒絕啟動；明文只在明確的純 HTTP 部署出現。

### SEC-09 Medium / P2 — 頁面路徑未消毒與 panic
**證據**：`loadpagefromweb.go:116,119` 以 `app.Path + page + ".json"` 拼接，`page` 來自 `r.PathValue("pageName")` 未消毒；`PrintPage`（`:79`）每次請求 `filepath.Walk(app.Path)`。`funcz.go:107-112` `getArrayValueByMonth` 以月份索引 `a[i]` 未檢查 `len(a)`；`:128-129` `getArrayValueByIndex` 直接 `a[idx]`。
**影響**：panic 導致請求中斷（DoS）；路徑拼接在防禦上不可預期；大模板目錄造成每次請求的 I/O 放大。
**改善計畫**：`pageName` 限 `^[A-Za-z0-9_-]+$`，並用 `filepath.Join` + `Rel` 邊界檢查；兩個索引函式改回傳 `(any, error)` 或安全回 `nil`；`PrintPage` 改用已知的檔案清單而非每次全目錄 `Walk`。
**驗收程式**：
```go
// TestPageNameRejected：page = "../secret", "a/b", ".." → 400/404
// TestIndexOutOfRange：空陣列 / idx >= len → 不 panic
```
**改善目標**：越界與穿越輸入 100% 被拒；模板函式零 panic。

### SEC-10 Medium / P2 — `StaticFileServer.ServeHTTP` 行為錯誤
**證據**：`staticfileserver.go:60-84` `ServeHTTP` 只做 `os.Stat`，檔案存在時並不回應內容，而是呼叫 `http.Handle("/", ...)` 寫入全域 `DefaultServeMux`（重複呼叫會 panic），且函式直接返回；缺檔時才回 index 或 403。`AddRouter`（`:86-89`）則正確使用傳入的 mux。另 `:61-67` 以 `filepath.Abs` + `filepath.Join` 組路徑，`Join` 會 `Clean`，經實測邏輯目前無法單靠 `..` 脱離 `StaticPath`，故**不宣稱已確認的穿越**；問題在行為不可預期與錯誤訊息洩漏（`:64,79` 直接回 `err.Error()`）。
**改善計畫**：刪除或重寫 `ServeHTTP` 為直接 `fs.ServeHTTP`（或改用 `http.ServeFile`）；統一走 `AddRouter`；錯誤回通用訊息，細節只寫 log。
**驗收程式**：
```go
// TestServeHTTPReturnsFile：請求既有檔案 → 200 且內容正確
// TestServeHTTPNoGlobalMux：呼叫兩次 ServeHTTP 不 panic，DefaultServeMux 未被污染
```
**改善目標**：`ServeHTTP` 與 `AddRouter` 行為一致；全域 mux 零寫入。

### SEC-11 Medium / P2 — Calendar 通配 CORS 與全域路由
**證據**：`calendar.go:111` `Access-Control-Allow-Origin: *`；`:148-150` `AddRouter` 忽略傳入的 `router`，直接 `http.HandleFunc("GET /calendar", ...)` 寫全域 mux。
**影響**：任何網站可跨來源讀取日曆 API；全域註冊與其他模組衝突。
**改善計畫**：改用傳入的 `router.HandleFunc`；CORS 改為與 `CheckCROS` 一致的允許清單精確比對。
**驗收程式**：
```go
// TestCalendarUsesPassedMux：用 httptest 註冊後請求 /calendar → 200；DefaultServeMux 不含該路由
// TestCalendarCORS：非允許 Origin → 無 ACAO
```
**改善目標**：零全域註冊；CORS 與全域策略一致。

### SEC-12 Medium / P2 — 錯誤回應洩漏與 `Error2SSE` 遮蔽 bug
**證據**：`errorexecuter.go:22-27` `Message2Web` 回 `Access-Control-Allow-Origin: *` 且以未 escape 的 `err.Error()` 拼 JSON（`"` 可破壞結構）。`:39-44` `Error2SSE` 內層 `url := os.Getenv(...)` 遮蔽外層 `url`，外層 `url` 永遠為空，env 回退永不生效。
**改善計畫**：回應改 `json.Marshal`；CORS 改允許清單；修正遮蔽（改用 `envURL` 變數）；錯誤訊息只回通用文字，細節寫 log。
**驗收程式**：
```go
// TestMessage2WebValidJSON：err 含雙引號/換行 → 回應仍是合法 JSON
// TestError2SSEUsesEnvURL：未傳 url 時以 SSEServerURL 送出（mock server 可收到）
```
**改善目標**：所有錯誤回應合法 JSON；`SSEServerURL` 回退可運作。

### SEC-13 Medium / P2 — ntfy 未驗證發送
**證據**：`ntfy.go:44-61` `SendFromWeb` 未驗證身分、`ReadAll(r.Body)` 無上限，任何人可 POST 任意訊息並觸發 `go app.Send(&msg)`；`Send`（`:41`）忽略 `http.Post` 的錯誤。topic 驗證本身正確（見 §2）。
**改善計畫**：加身分驗證（session/JWT）；`http.MaxBytesReader` 限 body（建議 ≤ 16 KiB）；檢查 `http.Post` 錯誤並回傳適當狀態碼。
**驗收程式**：
```go
// TestSendFromWebRequiresAuth：無憑證 → 401
// TestSendFromWebBodyLimit：超過上限 → 413
```
**改善目標**：未驗證發送 0 次；body 大小固定上限。

### SEC-14 Medium / P2 — 登入無速率限制與 token 存儲
**證據**：`libs/dblogin` 登入驗證直接比對 bcrypt（cost 14，正確），但未見速率限制/鎖定；`authorize.go:17,23` 用 `!=` 直接比對 session/CSRF token（非常數時間）；登入後 `user.SessionToken` / `user.CSRFToken` 明文存於記憶體 `app.users`（單一 session、無撤銷清單）。
**影響**：可暴力猜測；時序攻擊在本地可觀測；記憶體洩漏即 session 憑證全失。
**改善計畫**：加 IP/帳號速率限制與失敗鎖定；token 比對改 `subtle.ConstantTimeCompare`；session token 只存雜湊（或改用 server-side session store）。
**驗收程式**：
```go
// TestLoginRateLimited：連續失敗達門檻 → 429
// TestAuthorizeTimingSafe：錯誤 token 皆回同一錯誤訊息
```
**改善目標**：暴力嘗試在門檻內被阻擋；token 比對常數時間。

### SEC-15 Medium / P2 — 依賴掃描未完成與舊路由殘留
**證據**：本機無 `govulncheck`/`gosec`/`semgrep`/`trivy`；`go list -m all` 顯示大量 indirect 依賴（含 OPA、badger 等）。`libs/opa/opa.go:13,41` 仍用 `gorilla/mux`，與 `AGENTS.md`「新程式不可再引入 gorilla 路由」不一致（既有相容介面）。
**改善計畫**：CI 安裝 `govulncheck`（`govulncheck ./...`）與 `gosec`，升級有 CVE 的依賴；`libs/opa` 新介面改用 `*http.ServeMux`（保留舊 `AddRouter` 相容層）。
**驗收程式**：
```sh
govulncheck ./...   # 0 high/critical 可利用漏洞
gosec ./...         # 無 high/medium 未處理發現
```
**改善目標**：CI 每次建置都執行依賴掃描；`gorilla/mux` 只剩相容層。

### SEC-16 Low–Medium / P3 — 敏感資訊記錄與錯誤訊息
**證據**：`oauth.go:115` 印全部 Header；`staticfileserver.go:64,79`、`pages`、`oauth` 等多處直接回 `err.Error()`；`server.go:103,113` 用 `Logger.Fatal`（會 `os.Exit`，與 library 規則不一致）。
**改善計畫**：敏感 Header 不記錄；對外錯誤只回通用訊息，細節進 log（分級）；`Start` 改回傳錯誤而非 `Fatal`（或維持但文件化）。
**驗收程式**：
```go
// TestIsValidJWTDumpsNothing：呼叫後 stdout 無 Authorization 值
// TestErrorResponsesGeneric：內部錯誤回應不含檔案路徑/系統錯誤原文
```
**改善目標**：log 與回應中零 Authorization/祕密；對外錯誤皆通用。

---

## 4. 建議執行順序（不改程式前的準備）

1. **P0 立即（營運）**：SEC-01 撤銷密碼、SEC-02 通知通道停用預設 token（先以部署配置止血）。
2. **P1 第一批**：SEC-03 CORS、SEC-04 OPA、SEC-05 Session 加密、SEC-06 WebSocket、SEC-07 OAuth、SEC-08 TLS fail-closed。
3. **P2 第二批**：SEC-09～SEC-15。
4. **P3**：SEC-16 與 `AGENTS.md` 第 10 節已知待整理事項（`isms.ognore` 檔名）。

## 5. 驗收總門檻（所有改善完成後）

- `gofmt -l .` 無輸出；`go build ./...`、`go vet ./...`、`go test ./...` 全部通過。
- `grep -rn InsecureSkipVerify --include='*.go' .` 在非測試檔案中無輸出。
- `git ls-files` 中無任何 `envfile`（只有 `*.example`）。
- `govulncheck ./...` 無 high/critical 可利用漏洞。
- 上述各 SEC 的驗收程式全部通過。

# SEC-15 修復與掃描結果

- 狀態：**已推送**。
- 問題：本機無 `govulncheck`/`gosec`，依賴掃描未完成；`libs/opa` 仍用 `gorilla/mux`（既有相容介面）。

## 掃描與修復（只修此一問題）

1. 安裝 `govulncheck`（`go install golang.org/x/vuln/cmd/govulncheck@latest`）掃描：
   - 初次：1 個可利用漏洞 `GO-2026-7051`（`golang.org/x/net@v0.58.0` 的 IDNA CPU 耗損，`tlsconfig.go` 經 `idna` 觸發）。
   - `go get golang.org/x/net@v0.64.0` + `go mod tidy`（連帶升級 `x/crypto`、`x/sync`、`x/sys`、`x/text`），重掃結果：**No vulnerabilities found**。
2. 安裝 `gosec`（v2.31.0）掃描：初次 15 個發現。修掉其中唯一真實問題：
   - `libs/mail/config.go:60` 以 `math/rand`（`time.Now().UnixNano()` 種子）選 SMTP 組態，改用 `crypto/rand` + `math/big`。
   - 重掃：14 個發現，皆屬誤判或已緩解（見下）。
3. `libs/opa` 的 `gorilla/mux` 保留為既有相容介面（SEC-04 已改用 `*http.ServeMux` 註冊路由），不在本項改動。

## gosec 剩餘 14 個發現的判斷

| 類別 | 位置 | 判斷 |
|---|---|---|
| HIGH 路徑穿越（taint） | `staticfileserver.go:64`、`libs/pages/loadpagefromweb.go:78`、`libs/opa/rights.go:29` | SEC-09/SEC-10 已加 `Join`+`Rel` 邊界檢查與白名單 regex；taint 分析無法追蹤邊界檢查，屬誤判 |
| HIGH SSRF（taint） | `libs/errorexecuter/errorexecuter.go:60,65` | `Error2SSE`/`Error2AS` 的 URL 來自部署環境變數（`SSEServerURL`/`ActionScriptURL`），非使用者輸入；屬誤判 |
| MEDIUM XSS / file inclusion | `libs/pages/loadpagefromweb.go:85,125`、`libs/opa/rights.go:29`、`libs/mail/mail.go:71` | 模板用 `html/template`（SEC-09）、`rights.go` 有白名單 regex + `Rel` 檢查、mail 圖片路徑來自部署設定；屬誤判 |
| MEDIUM cookie | `libs/dblogin/login.go:43`、`logout.go:25` | CSRF cookie `HttpOnly:false` 為刻意設計（JS 需讀取），其餘 cookie 皆 `Secure`+`HttpOnly`+`SameSite=Strict` |
| LOW unhandled error | `libs/opa/accesstoken.go:69`、`examples/youtube-live-chat/main.go:64,247` | `json.Encode`/`CloseNow` 的錯誤無安全影響；保留 |

## 驗證

```sh
go vet ./libs/mail/
go test ./libs/mail/ -count=1        # [no test files]
go build ./...
govulncheck ./...                    # No vulnerabilities found
gosec -quiet ./...                   # 14 個發現（見上表判斷）
```

## 已知非本次問題

- `gofmt -l .` 仍列出全 repo 既有的 CRLF 行尾檔案（共 44 個），未在本修改中全域重排。

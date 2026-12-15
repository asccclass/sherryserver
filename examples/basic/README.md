# 標準應用程式範例

新建應用以此目錄為標準來源：server.go 為入口、router.go 註冊路由、envfile 提供設定。

## 在儲存庫中執行

本範例共用儲存庫的 go.mod，沒有巢狀 module。請先進入此目錄，設定與靜態資源以工作目錄為基準。

```powershell
cd examples/basic
# 若本機已有 envfile，保留並編輯它，不要覆寫。
if (-not (Test-Path envfile)) { Copy-Item envfile.example envfile }
# 產生隨機金鑰，僅供目前 PowerShell 工作階段使用，不輸出金鑰。
$keyBytes = New-Object byte[] 32
$rng = [System.Security.Cryptography.RandomNumberGenerator]::Create()
$rng.GetBytes($keyBytes)
$rng.Dispose()
$env:SessionCookieAuthKey = [Convert]::ToBase64String($keyBytes)
go run .
```

Bash 可用 `cp -n envfile.example envfile`，再用 `export SessionCookieAuthKey="$(openssl rand -base64 32)"` 設定金鑰。
部署時將穩定的隨機金鑰存入受保護的 envfile 或環境變數，不要每次啟動重新產生。
樣板刻意不提供共用金鑰；未填金鑰時應拒絕啟動。

開啟 http://localhost:8080/，並檢查 http://localhost:8080/healthz 回傳 ok。
系統已有的 PORT 等同名設定優先於 envfile。不要從儲存庫根目錄執行 go run ./examples/basic。

## 建立獨立應用

1. 複製本目錄至新應用目錄，包含 .gitignore、AGENTS.md、CLAUDE.md，但不複製本機 envfile、執行檔與其他執行產物。
2. 在新應用目錄執行 `go mod init example.com/myapp`（換成自己的 module path），再執行 `go get github.com/asccclass/sherryserver` 與 `go mod tidy`。
3. 依上述方式建立 envfile、產生金鑰，再執行 `go run .`。
4. 修改首頁或新增 API 時，保留 server.go 的啟動職責，在 router.go 註冊路由。

兩個 Go 原始檔同屬 package main；不要將套件根目錄的 server.go 複製進應用。

## 驗證

```sh
gofmt -l .
go build ./...
go vet ./...
go test ./...
```

完整規範見儲存庫的 docs/application-conventions.md；本目錄 AGENTS.md 可獨立供下游使用。

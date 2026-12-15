# 下游應用程式標準建立規範

適用於引用 github.com/asccclass/sherryserver 的新應用；套件維護另遵循根目錄 [AGENTS.md](../AGENTS.md)。

## 必要結構

除非使用者明確指定其他架構，必須建立 server.go、router.go、envfile。
兩個 Go 檔同屬 package main；唯一的 func main() 放在 server.go。
router.go 提供 NewRouter(srv *SherryServer.Server, documentRoot string) *http.ServeMux，集中註冊路由與靜態資源。
Go 不限制入口檔名；這是本專案要求的慣例。不要把套件根目錄的 server.go 當作應用入口複製。

## 啟動流程

1. godotenv.Load("envfile")，保留系統環境變數優先權。
2. 讀取 PORT、DocumentRoot、TemplateRoot，預設為 8080、www/html、www/template。
3. 呼叫 SherryServer.NewServer，檢查錯誤。
4. 呼叫 NewRouter，指定 srv.Server.Handler。
5. 呼叫 srv.Start()。

NewServer 也會載入 envfile，但入口仍須先載入，才能正確組成建構參數。
即使設定全部來自系統環境，目前仍須存在磁碟上的 envfile。
在應用目錄執行 go run .，不要只編譯單一入口檔。

## 樣板與 AI 指引

- [examples/basic](../examples/basic/README.md) 為可執行標準來源；主 README 的程式碼須與它一致。
- 將 envfile.example 複製成 envfile 並設定自己的金鑰；實際 envfile 不提交。
- 下游專案一併複製 basic 的 AGENTS.md、CLAUDE.md 與 .gitignore；若已存在指引，合併相關規則，不覆寫。
- go get 不會替下游安裝 AI 指引；應在下游工作目錄確認規則已載入。
- CLAUDE.md 用 @AGENTS.md 共用規則，不重複維護兩份全文。
- 新建時不自行改成 main.go、合併入口與路由或引入其他 Web 框架；既有應用只按使用者要求調整。
- YouTube 範例保留既有架構，定位為功能示範；新建專案以 basic 為準。

## 驗證

執行 gofmt -l .、go build ./...、go vet ./...、go test ./...，並確認首頁與 /healthz 回應。

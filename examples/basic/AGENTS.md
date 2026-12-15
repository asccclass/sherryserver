# 應用程式建立規範

本檔適用於引用 github.com/asccclass/sherryserver 的應用程式。
建立新專案時，將本檔與 CLAUDE.md 放在新專案根目錄。

- 除非使用者明確指定其他架構，新建應用必須使用 server.go、router.go、envfile。
- server.go 使用 package main，放唯一的 func main()，負責載入設定、建立服務、接上路由及啟動。
- router.go 使用 package main，提供 NewRouter(srv *SherryServer.Server, documentRoot string) *http.ServeMux，集中註冊路由。
- 路由使用標準 http.ServeMux 與 METHOD /path/{param} 語法，不新增其他 Web 框架。
- 先 godotenv.Load("envfile")，再讀取 PORT、DocumentRoot、TemplateRoot 與預設值，之後呼叫 NewServer、NewRouter、設定 srv.Server.Handler，最後 srv.Start()。
- 系統環境變數優先；NewServer 仍要求磁碟上存在 envfile，不可自行改成 .env 或僅嵌入設定。
- envfile.example 保存無機密樣板；本機 envfile 不提交。Cookie 簽章金鑰必須自行產生至少 32 bytes 隨機值。
- 使用 go run .，不要只執行 go run server.go。
- 新建時不自行改成 main.go 或合併入口與路由；既有專案只依使用者要求調整。
- 業務功能依應用需求分層，不必套用 sherryserver 套件的 libs/ 維護規則。
- 文件與註解使用繁體中文；修改後執行 gofmt -l .、go build ./...、go vet ./...、go test ./...。
- 驗證首頁與 GET /healthz，不能僅以編譯成功宣稱可正常啟動。

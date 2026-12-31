# SEC-10 修復與滲透測試結果

- 狀態：**未推送**，等待使用者確認後才 push。
- 問題：`StaticFileServer.ServeHTTP` 檔案存在時並不回應內容，而是呼叫 `http.Handle("/", ...)` 寫入全域 `DefaultServeMux`（重複呼叫 panic）；錯誤直接回 `err.Error()` 洩漏路徑與系統細節。

## 修改內容（只修此一問題）

1. `staticfileserver.go` 的 `ServeHTTP`：
   - 檔案存在時直接以 `http.FileServer(http.Dir(h.StaticPath)).ServeHTTP` 回應，不寫全域 mux。
   - 路徑以 `filepath.Join` + `filepath.Clean("/"+r.URL.Path)` 組裝，`http.Dir` 自行處理 `..` 邊界。
   - 缺檔維持既有行為：非 HTTPS 回 `403 HTTPS required`；HTTPS 回 `IndexPath` 並帶 HSTS。錯誤不再回 `err.Error()`。

未修改：`AddRouter`、`FixPrefix`、`GetHeader` 不變；不宣稱既有 `filepath.Abs`+`Join` 可穿越（經實測無法單靠 `..` 脱離 `StaticPath`）。

## 滲透測試（`staticfileserver_pentest_test.go`）

| 測試 | 攻擊/驗證方式 | 結果 |
|---|---|---|
| `TestPentestServeHTTPReturnsFile` | 請求既有 `hello.txt` | PASS，200 且內容正確 |
| `TestPentestServeHTTPNoGlobalMuxPollution` | 連續呼叫兩次 `ServeHTTP` | PASS，皆回 200，不 panic |
| `TestPentestServeHTTPMissingFileDoesNotLeak` | 缺檔且非 HTTPS | PASS，回 403 且 body 僅 `HTTPS required` |

執行指令與結果：

```sh
go vet .
go test . -v -count=1 -run 'TestPentestServeHTTP'
# 3 個測試全部 PASS（ok 0.156s）
go build ./...
# 通過
```

## 已知非本次問題

- `gofmt -l .` 仍列出全 repo 既有的 CRLF 行尾檔案（共 44 個），未在本修改中全域重排。

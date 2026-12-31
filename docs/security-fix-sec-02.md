# SEC-02 修復與滲透測試結果

- 狀態：**未推送**，等待使用者確認後才 push。
- 問題：`libs/errorexecuter/errorexecuter.go` 三處出站 HTTPS 皆使用 `InsecureSkipVerify: true`；`NewErrorExecuter` 在 `ErrorLineNotifyToken` 為空時使用硬編碼預設 token。

## 修改內容（只修此一問題）

1. 三處 `TLSClientConfig` 改為 `&tls.Config{MinVersion: tls.VersionTLS12}`，啟用系統憑證驗證，保留 10 秒 timeout。
   - `Error2SSE`、`Error2AS`、`Error2Line`。
2. `NewErrorExecuter` 在 `ErrorLineNotifyToken` 為空時回傳 `nil, fmt.Errorf("ErrorLineNotifyToken 未設定")`，移除硬編碼預設 token。

未修改：`server.go:187` 仍以 `_` 忽略 `NewErrorExecuter` 的錯誤，token 未設定時 `Server.Error` 為 `nil`（fail-closed，不再靜默使用外洩 token）。

## 滲透測試（`libs/errorexecuter/errorexecuter_pentest_test.go`）

攻擊情境：攻擊者以自簽憑證冒充 `notify-api.line.me` / SSE / ActionScript 端點，觀察請求是否送達攻擊者伺服器。

| 測試 | 攻擊/驗證方式 | 結果 |
|---|---|---|
| `TestPentestError2LineRejectsSelfSignedCert` | `httptest.NewTLSServer`（自簽憑證）冒充 `LineNotifyURL` | PASS，hits = 0，TLS 驗證失敗 |
| `TestPentestError2ASRejectsSelfSignedCert` | 自簽憑證冒充 `ActionScriptURL` | PASS，hits = 0 |
| `TestPentestError2SSERejectsSelfSignedCert` | 自簽憑證冒充 SSE URL | PASS，hits = 0 |
| `TestPentestNewErrorExecuterRejectsEmptyToken` | 清空 `ErrorLineNotifyToken` | PASS，回傳錯誤且 `nil` |
| `TestPentestNewErrorExecuterUsesConfiguredToken` | 設定 token | PASS，回傳設定值 |
| `TestError2LinePlainHTTPStillDelivers` | 正向控制：明文 HTTP 伺服器 | PASS，hits = 1 |

執行指令與結果：

```sh
go vet ./libs/errorexecuter/
go test ./libs/errorexecuter/ -v -count=1 -run 'TestPentest|TestError2LinePlainHTTP'
# 6 個測試全部 PASS（ok 0.714s）
go build ./...
go test ./libs/errorexecuter/ -count=1
# ok 0.464s
```

殘留檢查：生產程式碼中已無 `InsecureSkipVerify` 與硬編碼 token（grep 只剩測試檔註解）。

## 已知非本次問題

- `gofmt -l libs/errorexecuter` 仍列出 `errorexecuter.go` 與未修改的 `error.go`，屬既有的 CRLF 行尾問題，未在本修改中重排整個檔案，以免掩蓋實際變更。

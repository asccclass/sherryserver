# SEC-16 修復與滲透測試結果

- 狀態：**已推送**。
- 問題：多處對外回 `err.Error()`（內部細節洩漏）；`server.go` 用 `Logger.Fatal`（`os.Exit`，library 不應終止主程式）；`oauth.go` 印全部 Header（SEC-07 已修）。

## 修改內容（只修此一問題）

1. `server.go`：`Start` 與 `gracefulShutdown` 的 4 處 `Logger.Fatal` 改為 `Logger.Error`（簽章不變；不再 `os.Exit` 主程式）。
2. `libs/opa/accesstoken.go`、`libs/opa/rights.go`、`libs/opa/middleware.go`、`libs/oauth/fisa.go`：對外錯誤改回通用訊息（`unauthorized`/`internal error`），不再回 `err.Error()`。

未修改：`Start` 的公開簽章（依 `AGENTS.md` 不得破壞）；`IsValidJWT` 已於 SEC-07 移除 Header 印出。

## 滲透測試（`libs/opa/opa_sec16_pentest_test.go`）

| 測試 | 攻擊/驗證方式 | 結果 |
|---|---|---|
| `TestPentestErrorResponsesGeneric` | 無憑證請求 `CheckRightsFromWeb` | PASS，回 `unauthorized`，不含內部細節 |
| `TestPentestMiddlewareErrorGeneric` | 無憑證經 `Authorize` middleware | PASS，`errMsg` 為通用訊息 |
| `TestPentestAccessTokenGenericError` | 無憑證請求 `getAccessTokenFromWeb` | PASS，回 `401`，不含 `Authorization`/`Bearer` 細節 |

執行指令與結果：

```sh
go vet ./libs/opa/ ./libs/oauth/ .
go test ./libs/opa/ -v -count=1 -run 'TestPentest'
# 8 個測試全部 PASS（ok 0.171s，含 SEC-04 既有測試）
go build ./...
# 通過
```

## 已知非本次問題

- `gofmt -l .` 仍列出全 repo 既有的 CRLF 行尾檔案（共 44 個），未在本修改中全域重排。

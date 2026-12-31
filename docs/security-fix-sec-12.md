# SEC-12 修復與滲透測試結果

- 狀態：**未推送**，等待使用者確認後才 push。
- 問題：`Message2Web` 以未 escape 的 `err.Error()` 拼 JSON（`"` 可破壞結構）且回 wildcard CORS；`Error2SSE` 內層 `url := os.Getenv(...)` 遮蔽外層 `url`，env 回退永不生效。

## 修改內容（只修此一問題）

1. `libs/errorexecuter/errorexecuter.go`：
   - `Message2Web` 改用 `json.Marshal` 序列化 `map[string]string{title: err.Error()}`，序列化失敗回 `500`；移除 `Access-Control-Allow-Origin: *`。
   - `Error2SSE` 內層變數改名 `envURL`，並賦回外層 `url`，env 回退恢復正常。

未修改：`Error2AS`/`Error2Line` 的 TLS `MinVersion` 與 10 秒 timeout（SEC-02 已修）；`NewErrorExecuter` 的 token 檢查不變。

## 滲透測試（`libs/errorexecuter/errorexecuter_sec12_pentest_test.go`）

| 測試 | 攻擊/驗證方式 | 結果 |
|---|---|---|
| `TestPentestMessage2WebValidJSON` | err 含 `"`、`\\`、換行 | PASS，回應為合法 JSON 且解碼內容正確；無 ACAO |
| `TestPentestError2SSEUsesEnvURL` | 未傳 url、設 `SSEServerURL` 指向假伺服器 | PASS，hits=1 |

執行指令與結果：

```sh
go vet ./libs/errorexecuter/
go test ./libs/errorexecuter/ -v -count=1 -run 'TestPentestMessage2WebValidJSON|TestPentestError2SSEUsesEnvURL'
# 2 個測試全部 PASS（ok 0.858s）
go build ./...
# 通過
```

## 已知非本次問題

- `gofmt -l .` 仍列出全 repo 既有的 CRLF 行尾檔案（共 44 個），未在本修改中全域重排。

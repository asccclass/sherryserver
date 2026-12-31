# SEC-13 修復與滲透測試結果

- 狀態：**已推送**。
- 問題：`SendFromWeb` 未驗證身分、`ReadAll` 無上限，任何人可 POST 任意訊息觸發 `go app.Send(&msg)`；`Send` 忽略 `http.Post` 錯誤且無 timeout。

## 修改內容（只修此一問題）

1. `libs/ntfy/ntfy.go`：
   - 新增 `authorized`：以環境變數 `NTFY_AUTH_TOKEN` 驗證 `Authorization: Bearer` 或 `?token=`，`crypto/subtle.ConstantTimeCompare` 比對；未設定時一律拒絕（fail-closed）。
   - `SendFromWeb`：未認證回 `401`；body 以 `http.MaxBytesReader` 限 16 KiB，超過回 `413`；JSON 解析失敗回 `400`；成功回 `202`（不再先寫 `200` 再寫錯誤）。
   - `Send`：改用 10 秒 timeout 的 `http.Client`，並檢查 `Post` 錯誤。

未修改：topic 驗證（`^[a-zA-Z0-9-_]+$`）與 `url.PathEscape` 不變。

## 滲透測試（`libs/ntfy/ntfy_pentest_test.go`）

| 測試 | 攻擊/驗證方式 | 結果 |
|---|---|---|
| `TestPentestSendFromWebRequiresAuth` | 無 token、錯誤 token、正確 token | PASS，未認證/錯誤皆 401；正確回 202 |
| `TestPentestSendFromWebBodyLimit` | 20 KiB body（上限 16 KiB） | PASS，回 413 |
| `TestPentestSendFromWebFailClosed` | 未設定 `NTFY_AUTH_TOKEN` | PASS，回 401 |

執行指令與結果：

```sh
go vet ./libs/ntfy/
go test ./libs/ntfy/ -v -count=1 -run 'TestPentest'
# 3 個測試全部 PASS（ok 0.671s）
go build ./...
# 通過
```

## 已知非本次問題

- `gofmt -l .` 仍列出全 repo 既有的 CRLF 行尾檔案（共 44 個），未在本修改中全域重排。

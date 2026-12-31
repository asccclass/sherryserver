# SEC-06 修復與滲透測試結果

- 狀態：**未推送**，等待使用者確認後才 push。
- 問題：`POST /sendsocketmessageinstring` 未驗證身分且無限 `ReadAll`，任何人可向所有訂閱者注入訊息；`Listen` 無認證；`BroadCastMessageWs` 持鎖時阻塞送出，慢訂閱者可卡死全體。

## 修改內容（只修此一問題）

1. `libs/socketio/socketio.go`：
   - 新增 `authorized`：以環境變數 `SOCKETIO_AUTH_TOKEN` 驗證 `Authorization: Bearer <token>` 或 `?token=`，`crypto/subtle.ConstantTimeCompare` 比對；未設定 token 時一律拒絕（fail-closed）。
   - `SendMessageInString`：未認證回 `401`；body 以 `http.MaxBytesReader` 限 64 KiB，超過回 `413`。
   - `Listen`：未認證回 `403`；連線結束時以 `removeSubscriber` 移除訂閱者（修復訂閱者外洩）。
   - `BroadCastMessageWs`：鎖內複製訂閱者清單後釋放鎖，再以非阻塞 `select/default` 送出，緩衝滿的訂閱者直接跳過。

未修改：`AddRouter` 路徑與公開簽章不變；`websocket.Accept(w, r, nil)` 的預設 Origin 驗證行為不變。

## 滲透測試（`libs/socketio/socketio_pentest_test.go`）

| 測試 | 攻擊/驗證方式 | 結果 |
|---|---|---|
| `TestPentestSendMessageRequiresAuth` | 無 token、錯誤 token、正確 token 各 POST 一次 | PASS，未認證與錯誤皆 401 且無廣播；正確回 200 並廣播 |
| `TestPentestSendMessageBodyLimit` | 70 KiB body（上限 64 KiB） | PASS，回 413 且無廣播 |
| `TestPentestBroadcastDoesNotBlockOnSlowSubscriber` | 無緩衝且無人讀取的慢訂閱者 + 快訂閱者，廣播須在 2 秒內完成 | PASS，快訂閱者收到訊息 |
| `TestPentestListenRequiresAuth` | 無 token 與正確 token 升級 WebSocket | PASS，未認證連線失敗；正確 token 成功 |

執行指令與結果：

```sh
go vet ./libs/socketio/
go test ./libs/socketio/ -v -count=1 -run 'TestPentest'
# 4 個測試全部 PASS（ok 0.597s）
go build ./...
# 通過
```

## 已知非本次問題

- `gofmt -l .` 仍列出全 repo 既有的 CRLF 行尾檔案（共 44 個），未在本修改中全域重排。

# SEC-11 修復與滲透測試結果

- 狀態：**未推送**，等待使用者確認後才 push。
- 問題：`AddRouter` 忽略傳入的 `router`，直接 `http.HandleFunc("GET /calendar", ...)` 寫全域 mux；`handleCalendar` 回 `Access-Control-Allow-Origin: *`，任何網站可跨來源讀取日曆 API。

## 修改內容（只修此一問題）

1. `libs/calendar/calendar.go`：
   - `AddRouter` 改用傳入的 `router.HandleFunc("GET /calendar", ...)`。
   - `handleCalendar` 移除 wildcard `Access-Control-Allow-Origin`（連同 `Allow-Methods`/`Allow-Headers`）；跨來源改由上層 `CheckCROS` 以允許清單精確比對處理。OPTIONS 仍回 200。

未修改：`generateCalendarData`、查詢參數解析與公開簽章不變。

## 滲透測試（`libs/calendar/calendar_pentest_test.go`）

| 測試 | 攻擊/驗證方式 | 結果 |
|---|---|---|
| `TestPentestCalendarUsesPassedMux` | 以新 mux 註冊後請求 `/calendar`；檢查 `DefaultServeMux` | PASS，200；`DefaultServeMux` 無 `GET /calendar` |
| `TestPentestCalendarNoWildcardCORS` | 以 `Origin: https://evil.example` 請求 | PASS，無 `Access-Control-Allow-Origin` |

執行指令與結果：

```sh
go vet ./libs/calendar/
go test ./libs/calendar/ -v -count=1 -run 'TestPentest'
# 2 個測試全部 PASS（ok 0.704s）
go build ./...
# 通過
```

## 已知非本次問題

- `gofmt -l .` 仍列出全 repo 既有的 CRLF 行尾檔案（共 44 個），未在本修改中全域重排。

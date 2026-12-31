# SEC-09 修復與滲透測試結果

- 狀態：**未推送**，等待使用者確認後才 push。
- 問題：`pageName` 未消毒即以 `app.Path + page + ".json"` 拼接；`PrintPage` 每次請求遍歷全目錄 `filepath.Walk`；`getArrayValueByMonth`/`getArrayValueByIndex` 未檢查長度即索引（panic）；錯誤回應直接洩漏 `err.Error()`。

## 修改內容（只修此一問題）

1. `libs/pages/loadpagefromweb.go`：
   - `pageName` 限 `^[A-Za-z0-9_-]+$`，不合法回 `400`。
   - 新增 `resolvePagePath`：`filepath.Join` + `filepath.Rel` 邊界檢查，逃出模板根目錄即拒絕。
   - `PrintPage` 移除全目錄 `Walk`，只用已知清單（主樣板 + 可選 `-sidebar.tpl`）；錯誤回通用訊息，不洩漏 `err.Error()`。
2. `libs/pages/funcz.go`：`getArrayValueByMonth` 與 `getArrayValueByIndex` 越界/負數/空陣列時回 `nil`，不 panic。

3. `ProcessElementTemplate`：樣板路徑由 `app.Path + name` 改為 `filepath.Join` + `filepath.Rel` 邊界檢查，不再依賴 `TemplateRoot` 帶尾斜線，`../` 逃出模板根目錄時回傳錯誤；`tpls` 為空時回傳錯誤。

未修改：`convertString2Interface` 與公開簽章不變；`PageService` 不變。

## 滲透測試（`libs/pages/pages_pentest_test.go`）

| 測試 | 攻擊/驗證方式 | 結果 |
|---|---|---|
| `TestPentestPageNameRejected` | `../secret`、`a/b`、`..`、`home.json`、`home tpl`、`%2e%2e` 皆經 `SetPathValue` 注入 | PASS，皆回 400；合法 `home` 回 200 並有輸出 |
| `TestPentestIndexOutOfRange` | 空陣列、越界、負 idx、短於 12 的月份陣列 | PASS，皆回 nil 不 panic；合法 idx 回正確值 |

執行指令與結果：

```sh
go vet ./libs/pages/
go test ./libs/pages/ -v -count=1 -run 'TestPentest'
# 2 個測試全部 PASS（ok 0.821s）
go build ./...
# 通過
```

## 已知非本次問題

- `gofmt -l .` 仍列出全 repo 既有的 CRLF 行尾檔案（共 44 個），未在本修改中全域重排。

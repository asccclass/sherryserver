# SEC-04 修復與滲透測試結果

- 狀態：**未推送**，等待使用者確認後才 push。
- 問題：OPA JWT 無 `exp`；`getAccessTokenFromWeb` 從未驗證 `ClientSecret`；`checkRights` 以未消毒的 `iss` 拼接 `rego/` 路徑。

## 修改內容（只修此一問題）

1. `libs/opa/opa.go`：
   - `newToken` 增加 `exp`（15 分鐘）與 `aud: sherryserver-opa`。
   - `parseToken` 經 `validateOPAClaims` 驗證：`exp` 必須存在且未過期、`aud` 必須正確、`iss`/`sub` 非空。
2. `libs/opa/accesstoken.go`：`getAccessTokenFromWeb` 要求 `ClientSecret`，透過 `X-Client-Secret` 標頭或 `clientSecret` 查詢參數傳入，以 `crypto/subtle.ConstantTimeCompare` 比對；未提供、錯誤或記錄本身為空皆回 `401`。
3. `libs/opa/rights.go`：`checkRights` 的 `system` 只允許 `^[A-Za-z0-9_-]+$`，並以 `filepath.Rel` 確認解析結果仍在 `rego/` 內。

未修改：`AddRouter` 仍用 `gorilla/mux`（既有相容介面）；`parseToken` 的 HS256 驗證邏輯不變。

## 滲透測試（`libs/opa/opa_pentest_test.go`）

| 測試 | 攻擊/驗證方式 | 結果 |
|---|---|---|
| `TestPentestParseTokenRejectsMissingExp` | 無 `exp` 的舊 token | PASS，拒絕 |
| `TestPentestParseTokenRejectsExpired` | `exp` 已過期 1 小時 | PASS，拒絕 |
| `TestPentestParseTokenRejectsWrongAudience` | `aud` 為 `other` | PASS，拒絕 |
| `TestNewTokenHasExpiryAndAudience` | 新簽 token | PASS，可驗證且 `exp` 未過期 |
| `TestPentestCheckRightsRejectsTraversal` | `iss` 為 `../../evil`、`../evil`、`a/b`、`..`、`evil.rego`，並在 `rego/` 外放誘餌檔案 | PASS，皆拒絕；合法名稱缺檔時回 `policy file not found` |
| `TestPentestAccessTokenRequiresClientSecret` | 有效 token + 未提供 / 錯誤 / 正確 `ClientSecret` | PASS，未提供與錯誤皆 401；正確回 200 並發新 token |

執行指令與結果：

```sh
go vet ./libs/opa/
go test ./libs/opa/ -v -count=1 -run 'TestPentest|TestNewToken'
# 6 個測試全部 PASS（ok 0.144s）
go build ./...
# 通過
```

## 已知非本次問題

- `gofmt -l libs/opa` 仍列出三個修改檔案，屬 repo 既有的 CRLF 行尾問題（全 repo 共 44 個檔案），未在本修改中全域重排。

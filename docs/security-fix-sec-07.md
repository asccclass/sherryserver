# SEC-07 修復與滲透測試結果

- 狀態：**未推送**，等待使用者確認後才 push。
- 問題：`GetFISAAccessToken` 以 GET 把 `client_secret` 放在 URL（會出現在代理、日誌與歷史）；外部請求無 timeout、無回應上限；`IsValidJWT` 把所有請求 Header 印到 stdout（含 Authorization、Cookie）。

## 修改內容（只修此一問題）

1. `libs/oauth/fisa.go`：
   - 新增 `fetchPOST`（`application/x-www-form-urlencoded`、10 秒 timeout、回應上限 1 MiB），`GetFISAAccessToken` 改用 POST。
   - 新增 `fetchGET`（10 秒 timeout、回應上限 1 MiB），`UrlFetch` 改走它；`GetFISAUserInfo` 維持 GET 但不含祕密。
2. `libs/oauth/oauth.go`：移除 `IsValidJWT` 印出全部 Header 的迴圈。

未修改：公開簽章不變；`UrlFetch` 保留但改走 timeout 版；`FISAAuthorize` 的 authorize URL 不含祕密，未動。

## 滲透測試（`libs/oauth/oauth_pentest_test.go`）

| 測試 | 攻擊/驗證方式 | 結果 |
|---|---|---|
| `TestPentestAccessTokenUsesPOSTNotGET` | 假 token 端點記錄 method、query 與 form | PASS，POST、query 無 secret、form 有 secret |
| `TestPentestExternalRequestTimeout` | 15 秒才回應的慢端點 | PASS，約 10 秒 timeout 回錯誤 |
| `TestPentestUserInfoUsesGETWithoutSecret` | UserInfo 端點記錄 query | PASS，GET 且 query 無 secret |
| `TestPentestIsValidJWTDoesNotPrintHeaders` | 攔截 stdout，帶 `Authorization` 與 `Cookie` 呼叫 `IsValidJWT` | PASS，無敏感 Header 輸出 |

執行指令與結果：

```sh
go vet ./libs/oauth/
go test ./libs/oauth/ -v -count=1 -run 'TestPentest'
# 4 個測試全部 PASS（ok 15.732s；慢端點測試含 10 秒 timeout 與 server 關閉等待）
go build ./...
# 通過
```

## 已知非本次問題

- `gofmt -l .` 仍列出全 repo 既有的 CRLF 行尾檔案（共 44 個），未在本修改中全域重排。

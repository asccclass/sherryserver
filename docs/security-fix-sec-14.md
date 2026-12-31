# SEC-14 修復與滲透測試結果

- 狀態：**已推送**。
- 問題：登入無速率限制/鎖定；`authorize.go` 以 `!=` 直接比對 session/CSRF token（非常數時間）；登入後 `SessionToken`/`CSRFToken` 明文存於記憶體 `app.users`。

## 修改內容（只修此一問題）

1. `libs/dblogin/dbloging.go`：新增以「IP + 使用者名稱」為鍵的失敗計數（mutex 保護），5 次失敗鎖定 1 分鐘；`hashToken` 將 token 以 SHA-256 雜湊（十六進位）。
2. `libs/dblogin/login.go`：鎖定期間回 `429`；失敗計數、成功清零；登入後伺服器只存 token 的雜湊值，明文只存在 cookie/header。
3. `libs/dblogin/authorize.go`：session/CSRF 改以 `crypto/subtle.ConstantTimeCompare` 比對雜湊值；錯誤訊息統一 `Unauthorized`。

未修改：bcrypt cost 14、`generateToken` 的 `crypto/rand`、`register` 的長度檢查不變。

## 滲透測試（`libs/dblogin/dblogin_pentest_test.go`）

| 測試 | 攻擊/驗證方式 | 結果 |
|---|---|---|
| `TestPentestLoginRateLimited` | 連續 5 次錯誤密碼後再用正確密碼 | PASS，前 5 次 401；第 6 次回 429 |
| `TestPentestAuthorizeTimingSafeAndHashed` | 登入後檢查存值；正確/錯誤 session 與 CSRF | PASS，伺服器只存雜湊；正確憑證通過；各種錯誤皆回同一 `Unauthorized` |

執行指令與結果：

```sh
go vet ./libs/dblogin/
go test ./libs/dblogin/ -v -count=1 -run 'TestPentest'
# 2 個測試全部 PASS（ok 5.778s）
go build ./...
# 通過
```

## 已知非本次問題

- `gofmt -l .` 仍列出全 repo 既有的 CRLF 行尾檔案（共 44 個），未在本修改中全域重排。

# SEC-03 修復與滲透測試結果

- 狀態：**未推送**，等待使用者確認後才 push。
- 問題：CORS 以 Aho-Corasick 子字串比對（`Search`）判斷 Origin 與方法；方法檢查誤用 `OriginAllow`；`GetPattern` 永遠回傳空字串；未處理 preflight。

## 修改內容（只修此一問題）

1. `croswords.go`：
   - 新增 `AhoCorasick.ContainsExact`：僅在 text 與 pattern 完全相等時回傳 true（不走 fail 鏈）。
   - `GetPattern` 改回傳 `patterns` 清單（`AddPattern` 時記錄），修復 `Access-Control-Allow-Methods` 永不輸出。
2. `cros.go`：`CheckCROS` 與 `CheckCROSNew` 共用 `handleCORS`：
   - Origin 與 `Access-Control-Request-Method` 皆用 `ContainsExact` 精確比對；方法檢查改用 `MethodAllow`。
   - preflight（`OPTIONS` + `Access-Control-Request-Method`）回 `204` 且不呼叫 next handler；僅在方法精確命中時設定 `Access-Control-Allow-Methods`。

未修改：`Access-Control-Allow-Credentials` 仍不設定（憑證需求時另議）；`Search` 公開簽章保留供其他用途。

## 滲透測試（`cros_pentest_test.go`）

允許清單：Origin `https://example.com`、`https://app.example.com`；方法 `POST`、`GET`。

| 測試 | 攻擊/驗證方式 | 結果 |
|---|---|---|
| `TestPentestCORSRejectsBypassOrigins` | 7 種繞過 Origin：`example.com.evil.example`、`example.com@evil.example`、`evil-example.com`、`:443`、`/evil`、大寫、子網域後綴 | PASS，皆無 `Access-Control-Allow-Origin` |
| `TestCORSAllowsExactOrigin` | 精確 Origin | PASS，回顯並呼叫 next |
| `TestPentestCORSRejectsBypassMethods` | `POSTX`、`XPOST`、`GETX`、`DELETE`、`POST ` preflight | PASS，無 `Allow-Methods`，回 204，不呼叫 next |
| `TestCORSPreflightAllowedMethod` | 允許方法 `post`（小寫）preflight | PASS，`Allow-Methods: POST, GET`、回 204 |
| `TestGetPatternReturnsAllPatterns` | `GetPattern(", ")` | PASS，回 `POST, GET` |
| `TestContainsExactIsNotSubstring` | 精確 vs 子字串 | PASS |

執行指令與結果：

```sh
go vet .
go test . -v -count=1 -run 'TestPentestCORS|TestCORS|TestGetPattern|TestContainsExact'
# 6 個測試全部 PASS（ok 0.115s）
go build ./...
# 通過
```

## 已知非本次問題

- `gofmt -l .` 目前列出 44 個檔案（含未修改檔案），屬 repo 既有的 CRLF 行尾問題，未在本修改中全域重排。

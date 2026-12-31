# SEC-08 修復與滲透測試結果

- 狀態：**未推送**，等待使用者確認後才 push。
- 問題：只設定 `sslCertification` 或 `sslKeyfile` 其中一個時，`mode()` 退回 `"http"`，伺服器靜默以明文啟動（fail-open）。

## 修改內容（只修此一問題）

1. `tlsconfig.go` 的 `tlsSettingsFromEnv`：非自動模式下，若 `sslCertification` 與 `sslKeyfile` 恰好一個為空，回傳錯誤 `sslCertification and sslKeyfile must be set together`。兩者皆空（明文 HTTP）或皆有（file-tls）維持合法。

未修改：自動 TLS 分支的衝突檢查、最低 TLS 1.2、`mode()` 與 `serve()` 不變。

## 滲透測試（`tlsconfig_pentest_test.go`）

| 測試 | 攻擊/驗證方式 | 結果 |
|---|---|---|
| `TestPentestTLSOnlyCertFileRejected` | 只設 `sslCertification` | PASS，回傳錯誤 |
| `TestPentestTLSOnlyKeyFileRejected` | 只設 `sslKeyfile` | PASS，回傳錯誤 |
| `TestTLSBothEmptyOrBothSetOK` | 兩者皆空 / 兩者皆有 | PASS，皆合法 |

執行指令與結果：

```sh
go vet .
go test . -v -count=1 -run 'TestPentestTLS|TestTLSBothEmptyOrBothSetOK'
# 3 個測試全部 PASS（ok 0.143s）
go build ./...
# 通過
```

## 已知非本次問題

- `gofmt -l .` 仍列出全 repo 既有的 CRLF 行尾檔案（共 44 個），未在本修改中全域重排。

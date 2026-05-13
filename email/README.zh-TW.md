# 郵件發送服務

這是一個使用 Go 編寫的 HTTP 服務，用於接收已簽名的 Webhook 請求，並透過 SMTP 發送郵件。

## 文件語言

- [English](README.md)
- [简体中文](README.zh-CN.md)
- [日本語](README.ja.md)
- [한국어](README.ko.md)
- [Français](README.fr.md)
- [Deutsch](README.de.md)

## 啟動參數

服務不使用設定檔，所有設定都透過命令列參數傳入。

必填參數：

- `-webhook-secret`：Webhook HMAC 簽名密鑰，也是客戶端用來產生簽名的 token。
- `-smtp-host`：SMTP 伺服器地址。
- `-smtp-from`：郵件寄件者。
- `-mail-to`：固定收件者，多個地址使用逗號分隔。

常用選填參數：

- `-http-address`：HTTP 監聽地址，預設為 `:8080`。
- `-smtp-port`：SMTP 伺服器連接埠，預設為 `587`。
- `-smtp-username`：SMTP 使用者名稱。
- `-smtp-password`：SMTP 密碼。
- `-smtp-use-tls`：是否啟用 TLS，預設為 `true`。連接埠 `465` 使用隱式 TLS，其他連接埠使用 STARTTLS。
- `-mail-cc`：固定副本收件者，多個地址使用逗號分隔。
- `-mail-bcc`：固定密件副本收件者，多個地址使用逗號分隔。
- `-mail-language`：郵件標題與正文固定標籤的語言，預設為 `en`。支援：`zh-cn`、`en`、`zh-tw`、`ja`、`ko`、`fr`、`de`。

## 啟動範例

```bash
go run . \
  -http-address ':8080' \
  -webhook-secret 'please-change-webhook-secret' \
  -smtp-host 'smtp.example.com' \
  -smtp-port 587 \
  -smtp-username 'user@example.com' \
  -smtp-password 'your-password' \
  -smtp-from 'user@example.com' \
  -smtp-use-tls=true \
  -mail-to 'receiver@example.com' \
  -mail-cc '' \
  -mail-bcc '' \
  -mail-language 'zh-tw'
```

## 請求範例

接口地址：`POST /send`

```bash
curl -X POST 'http://127.0.0.1:8080/send' \
  -H 'Content-Type: application/json' \
  -H 'Webhook-Id: 202512120001' \
  -H 'Webhook-Event: task.update' \
  -H 'Webhook-Timestamp: 1752345678' \
  -H 'Webhook-Signature: t=1752345678,v1=你的hmac簽名' \
  -d '{
    "protocolVersion": "1.0",
    "type": "webhook.assistant_final",
    "activeWorkspaceFolder": "lls/test",
    "payload": {
      "text": "事件文字內容",
      "deliveryAttempt": 1
    }
  }'
```

服務會自動產生郵件內容：

- 郵件標題由 `-mail-language` 控制。
- 郵件正文包含 Webhook 基本資訊、工作區目錄與 `payload.text` 中的事件文字。
- 若沒有 `payload.text`，會相容讀取 `payload.message`。

## Webhook 驗證

必須提供以下請求標頭：

- `Content-Type`：必須是 `application/json`。
- `Webhook-Id`：不可為空。
- `Webhook-Event`：不可為空。
- `Webhook-Timestamp`：秒級時間戳，必須在目前時間的正負五分鐘內。
- `Webhook-Signature`：格式為 `t=時間戳,v1=hmac簽名`。

簽名算法：

```text
簽名內容 = Webhook-Timestamp + "." + 原始請求體
簽名結果 = HMAC-SHA256(簽名內容, webhook-secret)
v1 = 簽名結果的十六進位字串
```

## 注意事項

- 請求體大小上限為一 MB。
- 連接埠 `465` 使用隱式 TLS。
- 其他啟用 TLS 的連接埠使用 STARTTLS。

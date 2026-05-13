# メール送信サービス

これは Go で書かれた HTTP サービスです。署名付き Webhook リクエストを受信し、SMTP 経由でメールを送信します。

## ドキュメント言語

- [English](README.md)
- [简体中文](README.zh-CN.md)
- [繁體中文](README.zh-TW.md)
- [한국어](README.ko.md)
- [Français](README.fr.md)
- [Deutsch](README.de.md)

## 起動オプション

設定ファイルは使用しません。すべての設定はコマンドラインオプションで渡します。

必須オプション：

- `-webhook-secret`：Webhook HMAC 署名シークレット。クライアントが署名を生成するための token でもあります。
- `-smtp-host`：SMTP サーバーホスト。
- `-smtp-from`：送信者メールアドレス。
- `-mail-to`：固定の宛先。複数のアドレスはカンマで区切ります。

主な任意オプション：

- `-http-address`：HTTP 待ち受けアドレス。既定値は `:8080`。
- `-smtp-port`：SMTP サーバーポート。既定値は `587`。
- `-smtp-username`：SMTP ユーザー名。
- `-smtp-password`：SMTP パスワード。
- `-smtp-use-tls`：TLS を有効にするかどうか。既定値は `true`。ポート `465` は implicit TLS を使用し、その他のポートは STARTTLS を使用します。
- `-mail-cc`：固定 CC 宛先。複数のアドレスはカンマで区切ります。
- `-mail-bcc`：固定 BCC 宛先。複数のアドレスはカンマで区切ります。
- `-mail-language`：メール件名と本文の固定ラベルの言語。既定値は `en`。対応値：`zh-cn`、`en`、`zh-tw`、`ja`、`ko`、`fr`、`de`。

## 起動例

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
  -mail-language 'ja'
```

## リクエスト例

エンドポイント：`POST /send`

```bash
curl -X POST 'http://127.0.0.1:8080/send' \
  -H 'Content-Type: application/json' \
  -H 'Webhook-Id: 202512120001' \
  -H 'Webhook-Event: task.update' \
  -H 'Webhook-Timestamp: 1752345678' \
  -H 'Webhook-Signature: t=1752345678,v1=your-hmac-signature' \
  -d '{
    "protocolVersion": "1.0",
    "type": "webhook.assistant_final",
    "activeWorkspaceFolder": "lls/test",
    "payload": {
      "text": "イベントテキスト",
      "deliveryAttempt": 1
    }
  }'
```

サービスはメール内容を自動生成します：

- 件名は `-mail-language` によって制御されます。
- 本文には Webhook 基本情報、ワークスペースフォルダー、`payload.text` のイベントテキストが含まれます。
- `payload.text` がない場合は、互換性のため `payload.message` を読み取ります。

## Webhook 検証

以下のヘッダーが必要です：

- `Content-Type`：`application/json` である必要があります。
- `Webhook-Id`：必須。
- `Webhook-Event`：必須。
- `Webhook-Timestamp`：秒単位のタイムスタンプで、現在時刻から前後五分以内である必要があります。
- `Webhook-Signature`：形式は `t=timestamp,v1=hmac-signature`。

署名アルゴリズム：

```text
signed payload = Webhook-Timestamp + "." + raw request body
signature = HMAC-SHA256(signed payload, webhook-secret)
v1 = hex encoded signature
```

## 注意事項

- リクエスト本文の上限は一 MB です。
- ポート `465` では implicit TLS を使用します。
- その他の TLS 有効ポートでは STARTTLS を使用します。

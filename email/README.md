# Email Sending Service

A Go HTTP service that receives signed webhook requests and sends email through SMTP.

## Documentation languages

- [简体中文](README.zh-CN.md)
- [繁體中文](README.zh-TW.md)
- [日本語](README.ja.md)
- [한국어](README.ko.md)
- [Français](README.fr.md)
- [Deutsch](README.de.md)

## Startup options

The service does not use a configuration file. All configuration is passed through command-line options.

Required options:

- `-webhook-secret`: webhook HMAC signing secret. This is also the token used by the client to generate signatures.
- `-smtp-host`: SMTP server host.
- `-smtp-from`: sender email address.
- `-mail-to`: fixed recipients. Separate multiple addresses with commas.

Common optional options:

- `-http-address`: HTTP listen address. Default: `:8080`.
- `-smtp-port`: SMTP server port. Default: `587`.
- `-smtp-username`: SMTP username.
- `-smtp-password`: SMTP password.
- `-smtp-use-tls`: whether to enable TLS. Default: `true`. Port `465` uses implicit TLS, other ports use STARTTLS.
- `-mail-cc`: fixed CC recipients. Separate multiple addresses with commas.
- `-mail-bcc`: fixed BCC recipients. Separate multiple addresses with commas.
- `-mail-language`: language for the email subject and fixed body labels. Default: `en`. Supported values: `zh-cn`, `en`, `zh-tw`, `ja`, `ko`, `fr`, `de`.

## Startup example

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
  -mail-language 'en'
```

## Request example

Endpoint: `POST /send`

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
    "messageId": "msg_...",
    "eventId": "evt_...",
    "eventSeq": 1,
    "sessionId": "...",
    "requestId": "...",
    "workspaceId": "...",
    "instanceId": "...",
    "timestamp": "...",
    "source": "vscode-extension",
    "workspaceFolders": [
      {
        "name": "test",
        "path": "lls/test",
        "isPrimary": true
      }
    ],
    "activeWorkspaceFolder": "lls/test",
    "payload": {
      "text": "event text content",
      "deliveryAttempt": 1
    }
  }'
```

The request body uses the webhook wrapper sent by the client.

The request body may contain extra fields. The service only reads the fields it needs.

The service automatically builds the email content:

- Subject: controlled by `-mail-language`. The default English format is `LLSOAIHOOK: Current workspace: workspace Content completed`.
- Body: includes webhook information, workspace folders, and the event text from `payload.text`. Fixed labels are translated according to `-mail-language`.
- If `payload.text` is missing, the service falls back to `payload.message` for compatibility.

Required fields:

- `type`: event type.
- `payload.text`: event text.
- If `payload.text` is missing, `payload.message` is required.

## Webhook verification

The service verifies these request headers:

- `Content-Type`: must be `application/json`. Parameters such as `charset` are allowed.
- `Webhook-Id`: required.
- `Webhook-Event`: required, for example `task.update`.
- `Webhook-Timestamp`: required. It must be a Unix timestamp in seconds and within plus or minus five minutes of the current time.
- `Webhook-Signature`: format: `t=timestamp,v1=hmac-signature`.

Signature algorithm:

```text
signed payload = Webhook-Timestamp + "." + raw request body
signature = HMAC-SHA256(signed payload, webhook-secret)
v1 = hex encoded signature
```

Recipients are fixed by startup options:

- `-mail-to`: required recipient list. Separate multiple addresses with commas.
- `-mail-cc`: optional CC list. Separate multiple addresses with commas.
- `-mail-bcc`: optional BCC list. Separate multiple addresses with commas.

## Signature example

Use openssl to calculate a signature:

```bash
TS="1752345678"
BODY='{"type":"webhook.assistant_final",...}'
SECRET="please-change-webhook-secret"
V1=$(printf '%s.%s' "$TS" "$BODY" | openssl dgst -sha256 -hmac "$SECRET" -hex | awk '{print $2}')
echo "t=$TS,v1=$V1"
```

## Response format

Success:

```json
{"message":"邮件发送成功"}
```

Failure:

```json
{"error":"error description"}
```

Status codes:

- `400 Bad Request`: invalid request body or missing required fields.
- `401 Unauthorized`: signature verification failed.
- `405 Method Not Allowed`: only POST is supported.
- `500 Internal Server Error`: email sending failed.

## Notes

- Request body size limit is one MB.
- When `-smtp-use-tls=true` and the port is `465`, the service uses implicit TLS to connect to the SMTP server.
- When `-smtp-use-tls=true` and the port is not `465`, the SMTP server must support STARTTLS.

# 邮件发送服务

这是一个使用 Go 编写的 HTTP 接收 Webhook 并通过 SMTP 发送邮件的服务。

## 启动参数

不再使用配置文件，所有配置都通过启动参数传入。

必填参数：

- `-webhook-secret`：Webhook HMAC 签名密钥
- `-smtp-host`：SMTP 服务器地址
- `-smtp-from`：邮件发件人
- `-mail-to`：固定收件人，多个用英文逗号分隔

常用可选参数：

- `-http-address`：HTTP 监听地址，默认 `:8080`
- `-smtp-port`：SMTP 服务器端口，默认 `587`
- `-smtp-username`：SMTP 用户名
- `-smtp-password`：SMTP 密码
- `-smtp-use-tls`：是否启用 TLS，默认 `true`。端口 `465` 使用隐式 TLS，其他端口使用 STARTTLS
- `-mail-cc`：固定抄送人，多个用英文逗号分隔
- `-mail-bcc`：固定密送人，多个用英文逗号分隔
- `-mail-language`：邮件标题和正文固定标签语言，默认 `en`，可选值：`zh-cn`、`en`、`zh-tw`、`ja`、`ko`、`fr`、`de`

## 启动示例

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

## 请求示例

接口地址：`POST /send`

```bash
curl -X POST 'http://127.0.0.1:8080/send' \
  -H 'Content-Type: application/json' \
  -H 'Webhook-Id: 202512120001' \
  -H 'Webhook-Event: task.update' \
  -H 'Webhook-Timestamp: 1752345678' \
  -H 'Webhook-Signature: t=1752345678,v1=你的hmac签名' \
  -d '{
    "protocolVersion": "1.0",
    "type": "model.text_delta",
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
        "name": "...",
        "path": "...",
        "isPrimary": true
      }
    ],
    "activeWorkspaceFolder": "...",
    "payload": {
      "message": {
        "content": "事件具体数据"
      },
      "deliveryAttempt": 1
    }
  }'
```

请求体使用前端发送的 Webhook 包装结构。

请求体可以包含额外字段，服务只读取当前需要的字段。

服务会自动生成邮件内容：

- 邮件标题：由 `-mail-language` 控制语言，默认英文格式 `LLSOAIHOOK: Current workspace: 当前工作区 Content completed`
- 邮件正文：包含 Webhook 基本信息、工作区目录、`payload.text` 中的事件文本，其中固定标签由 `-mail-language` 控制语言
- 如果没有 `payload.text`，则兼容读取 `payload.message` 中的事件具体数据

必填字段：

- `type`：事件类型
- `payload.text`：事件文本
- 如果没有 `payload.text`，则 `payload.message` 必填

## Webhook 校验

接口会校验以下请求头：

- `Content-Type`：必须为 `application/json`，允许带 `charset` 等参数
- `Webhook-Id`：不能为空
- `Webhook-Event`：不能为空，例如 `task.update`
- `Webhook-Timestamp`：不能为空，必须是秒级时间戳，且在当前时间的 ±5 分钟内
- `Webhook-Signature`：格式为 `t=时间戳,v1=hmac签名`

签名算法：

```text
签名内容 = Webhook-Timestamp + "." + 原始请求体
签名结果 = HMAC-SHA256(签名内容, webhook-secret)
v1 = 签名结果的十六进制字符串
```

收件人固定由启动参数传入：

- `-mail-to`：收件人列表，必填，多个用英文逗号分隔
- `-mail-cc`：抄送列表，选填，多个用英文逗号分隔
- `-mail-bcc`：密送列表，选填，多个用英文逗号分隔

## 签名示例

使用 openssl 计算签名：

```bash
TS="1752345678"
BODY='{"type":"model.text_delta",...}'
SECRET="please-change-webhook-secret"
V1=$(printf '%s.%s' "$TS" "$BODY" | openssl dgst -sha256 -hmac "$SECRET" -hex | awk '{print $2}')
echo "t=$TS,v1=$V1"
```

## 响应格式

成功：

```json
{"message":"邮件发送成功"}
```

失败：

```json
{"error":"错误描述"}
```

错误状态码：

- `400 Bad Request`：请求体格式错误、必填字段缺失
- `401 Unauthorized`：签名校验失败
- `405 Method Not Allowed`：仅支持 POST 请求
- `500 Internal Server Error`：邮件发送失败

## 注意事项

- 请求体大小上限为 1 MB
- 当 `-smtp-use-tls=true`（默认）且端口为 `465` 时，服务使用隐式 TLS 连接 SMTP 服务器
- 当 `-smtp-use-tls=true`（默认）且端口不是 `465` 时，服务要求 SMTP 服务器必须支持 STARTTLS

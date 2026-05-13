# 이메일 전송 서비스

이 서비스는 Go 로 작성된 HTTP 서비스입니다. 서명된 Webhook 요청을 받고 SMTP 를 통해 이메일을 전송합니다.

## 문서 언어

- [English](README.md)
- [简体中文](README.zh-CN.md)
- [繁體中文](README.zh-TW.md)
- [日本語](README.ja.md)
- [Français](README.fr.md)
- [Deutsch](README.de.md)

## 시작 옵션

설정 파일을 사용하지 않습니다. 모든 설정은 명령줄 옵션으로 전달합니다.

필수 옵션:

- `-webhook-secret`: Webhook HMAC 서명 비밀값입니다. 클라이언트가 서명을 생성하는 token 으로도 사용됩니다.
- `-smtp-host`: SMTP 서버 호스트입니다.
- `-smtp-from`: 발신자 이메일 주소입니다.
- `-mail-to`: 고정 수신자입니다. 여러 주소는 쉼표로 구분합니다.

주요 선택 옵션:

- `-http-address`: HTTP 수신 주소입니다. 기본값은 `:8080` 입니다.
- `-smtp-port`: SMTP 서버 포트입니다. 기본값은 `587` 입니다.
- `-smtp-username`: SMTP 사용자 이름입니다.
- `-smtp-password`: SMTP 비밀번호입니다.
- `-smtp-use-tls`: TLS 사용 여부입니다. 기본값은 `true` 입니다. 포트 `465` 는 implicit TLS 를 사용하고, 다른 포트는 STARTTLS 를 사용합니다.
- `-mail-cc`: 고정 참조 수신자입니다. 여러 주소는 쉼표로 구분합니다.
- `-mail-bcc`: 고정 숨은참조 수신자입니다. 여러 주소는 쉼표로 구분합니다.
- `-mail-language`: 이메일 제목과 본문 고정 라벨 언어입니다. 기본값은 `en` 입니다. 지원 값: `zh-cn`, `en`, `zh-tw`, `ja`, `ko`, `fr`, `de`.

## 시작 예시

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
  -mail-language 'ko'
```

## 요청 예시

엔드포인트: `POST /send`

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
      "text": "이벤트 텍스트",
      "deliveryAttempt": 1
    }
  }'
```

서비스는 이메일 내용을 자동으로 생성합니다:

- 제목은 `-mail-language` 로 제어됩니다.
- 본문에는 Webhook 기본 정보, 작업 영역 폴더, `payload.text` 의 이벤트 텍스트가 포함됩니다.
- `payload.text` 가 없으면 호환성을 위해 `payload.message` 를 읽습니다.

## Webhook 검증

다음 요청 헤더가 필요합니다:

- `Content-Type`: `application/json` 이어야 합니다.
- `Webhook-Id`: 필수입니다.
- `Webhook-Event`: 필수입니다.
- `Webhook-Timestamp`: 초 단위 타임스탬프이며 현재 시간 기준 앞뒤 오분 이내여야 합니다.
- `Webhook-Signature`: 형식은 `t=timestamp,v1=hmac-signature` 입니다.

서명 알고리즘:

```text
signed payload = Webhook-Timestamp + "." + raw request body
signature = HMAC-SHA256(signed payload, webhook-secret)
v1 = hex encoded signature
```

## 참고 사항

- 요청 본문 크기 제한은 일 MB 입니다.
- 포트 `465` 는 implicit TLS 를 사용합니다.
- TLS 가 활성화된 다른 포트는 STARTTLS 를 사용합니다.

# LLS OAI Webhook 서비스

[LLS OAI](https://github.com/liliangshan/liliangshan.openapi-compatible-copilot) 확장 기능의 원격 근무(Remote Work) 모듈을 위한 Webhook 서비스 참조 구현 애플리케이션입니다.

## 📡 원격 근무 및 Webhook

[LLS OAI 확장 기능](https://github.com/liliangshan/liliangshan.openapi-compatible-copilot)의 Remote Work 모듈은 원격 서버와 통신하기 위한 두 개의 채널을 지원합니다:

- **WebSocket** — 실시간 양방향 통신, 즉각적인 상호작용이 필요한 시나리오에 적합
- **Webhook** — HTTP 콜백 모드, 서버 푸시 및 이벤트 전달에 적합

이 프로젝트는 Remote Work 모듈의 **Webhook 채널**의 오픈 소스 참조 구현입니다. LLS OAI 확장 기능에서 `server.chat_message` 이벤트 요청을 수신하고 반환되는 `model.*` 수명 주기 이벤트를 처리하는 방법을 보여줍니다.

## 🚀 빠른 시작

### 빌드

```bash
cd email
./build-linux-amd64.sh
```

### 구성

LLS OAI 확장 기능의 Remote Work 설정에서:

1. **Webhook** 채널을 활성화합니다
2. Webhook URL을 이 서비스의 주소로 설정합니다 (예: `https://your-server.com/webhook`)
3. 설정을 저장하면 확장 기능이 자동으로 이 주소로 이벤트를 보내고 받습니다

## 📖 프로토콜 설명

이 서비스는 LLS OAI Remote Work 프로토콜을 따릅니다:

| 이벤트 유형 | 방향 | 설명 |
|-----------|------|------|
| `server.chat_message` | → 서버 | 확장 기능이 서버로 보내며, 프롬프트와 requestId를 포함합니다 |
| `model.*` | ← 서버 | 서버 응답, 요청 시작, 스트리밍 출력, 도구 호출, 완료, 오류 등을 포함합니다 |

모든 이벤트는 `requestId`를 사용하여 요청-응답 상관 관계를 유지하므로 이벤트 흐름의 완전성이 보장됩니다.

## 🤝 기여를 환영합니다

LLS OAI용 자체 Webhook 애플리케이션을 개발하는 개발자를 환영합니다! 다음과 같은 경우:

- 🔧 **기능 확장** — 인증, 로깅, 분석 등의 추가
- 🌐 **프로토콜 어댑터** — 다양한 백엔드 서비스나 AI 제공자에 연결
- 📊 **모니터링 통합** — 모니터링 시스템 및 로그 서비스와 통합
- 🔒 **보안 강화** — SSL/TLS, IP 화이트리스트 등의 추가

구현을 공유하기 위해 Pull Request나 Issue를 자유롭게 제출해 주세요!

## 📚 관련 리소스

- [LLS OAI 확장 기능](https://github.com/liliangshan/liliangshan.openapi-compatible-copilot) — 여러 AI 제공자와 원격 근무를 지원하는 VS Code 확장 기능
- [llsoai-websocket](https://github.com/liliangshan/llsoai-websocket) — WebSocket 서비스의 참조 구현
- [호스팅 서비스 (중국 본토)](https://oai.hlwidc.com)
- [호스팅 서비스 (해외)](https://oai.zhineng.dev)

> 🔒 **개인정보 보호 고지** — 호스팅 서비스를 사용할 때, 우리는 귀하의 데이터를 저장하거나 백업하지 않습니다.

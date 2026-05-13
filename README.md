# LLS OAI Webhook Service

A reference implementation application providing Webhook service for the Remote Work module of the [LLS OAI](https://github.com/liliangshan/liliangshan.openapi-compatible-copilot) extension.

## 📡 Remote Work and Webhook

The Remote Work module of [LLS OAI extension](https://github.com/liliangshan/liliangshan.openapi-compatible-copilot) supports two channels for communicating with a remote server:

- **WebSocket** — Real-time bidirectional communication, suitable for scenarios requiring instant interaction
- **Webhook** — HTTP callback mode, suitable for server push and event forwarding

This project is an open-source reference implementation of the **Webhook channel** for the Remote Work module, demonstrating how to receive `server.chat_message` event requests from the LLS OAI extension and handle the returned `model.*` lifecycle events.

## 🚀 Quick Start

### Build

```bash
cd email
./build-linux-amd64.sh
```

### Configuration

In the LLS OAI extension's Remote Work settings:

1. Enable the **Webhook** channel
2. Set the Webhook URL to this service address (e.g., `https://your-server.com/webhook`)
3. After saving the settings, the extension will automatically send and receive events to/from this address

## 📖 Protocol Description

The service follows the LLS OAI Remote Work protocol:

| Event Type | Direction | Description |
|------------|-----------|-------------|
| `server.chat_message` | → Server | Extension sends to server, containing prompt and requestId |
| `model.*` | ← Server | Server response, containing request start, streaming output, tool calls, completion, errors, etc. |

All events use `requestId` for request-response correlation, ensuring the integrity of event flow.

## 🤝 Welcome Contributions

We welcome developers to build their own Webhook applications for LLS OAI! Whether it's:

- 🔧 **Feature Extensions** — Add authentication, logging, analytics, etc.
- 🌐 **Protocol Adaptation** — Integrate with different backend services or AI providers
- 📊 **Monitoring Integration** — Integrate with monitoring systems and log services
- 🔒 **Security Enhancement** — Add SSL/TLS, IP whitelists, etc.

Feel free to submit Pull Requests or Issues to share your implementation!

## 📚 Related Resources

- [LLS OAI Extension](https://github.com/liliangshan/liliangshan.openapi-compatible-copilot) — VS Code extension supporting multiple AI providers and remote work
- [llsoai-websocket](https://github.com/liliangshan/llsoai-websocket) — Reference implementation of WebSocket service
- [Hosted Service (China)](https://oai.hlwidc.com)
- [Hosted Service (Overseas)](https://oai.zhineng.dev)

> 🔒 **Privacy Notice** — When using our hosted service, we do not store or back up any of your data.
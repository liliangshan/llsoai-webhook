# LLS OAI Webhook 服务

为 [LLS OAI](https://github.com/liliangshan/liliangshan.openapi-compatible-copilot) 扩展远程办公（Remote Work）模块提供 Webhook 服务的参考实现应用。

## 📡 远程办公与 Webhook

[LLS OAI 扩展](https://github.com/liliangshan/liliangshan.openapi-compatible-copilot) 的 Remote Work 模块支持两种通道与远程服务器通信：

- **WebSocket** — 实时双向通信，适合需要即时交互的场景
- **Webhook** — HTTP 回调模式，适合服务器推送和事件转发

本项目是 Remote Work 模块 **Webhook 通道** 的开源参考实现，展示了如何接收来自 LLS OAI 扩展的 `server.chat_message` 事件请求，并处理返回的 `model.*` 生命周期事件。

## 🚀 快速开始

### 构建

```bash
cd email
./build-linux-amd64.sh
```

### 配置

在 LLS OAI 扩展的 Remote Work 设置中：

1. 启用 **Webhook** 通道
2. 设置 Webhook URL 为本服务地址（如 `https://your-server.com/webhook`）
3. 保存设置后，扩展将自动向该地址发送和接收事件

## 📖 协议说明

服务遵循 LLS OAI Remote Work 协议：

| 事件类型 | 方向 | 说明 |
|---------|------|------|
| `server.chat_message` | → 服务端 | 扩展发送给服务器，包含 prompt 和 requestId |
| `model.*` | ← 服务端 | 服务器响应，包含请求开始、流式输出、工具调用、完成、错误等事件 |

所有事件使用 `requestId` 进行请求-响应关联，确保事件流转的完整性。

## 🤝 欢迎贡献

我们欢迎开发者为 LLS OAI 开发自己的 Webhook 应用！无论是：

- 🔧 **功能扩展** — 添加认证、日志、分析等功能
- 🌐 **协议适配** — 对接不同的后端服务或 AI 提供商
- 📊 **监控集成** — 与监控系统、日志服务集成
- 🔒 **安全增强** — 添加 SSL/TLS、IP 白名单等安全特性

请随时提交 Pull Request 或 Issue，分享你的实现！

## 📚 相关资源

- [LLS OAI 扩展](https://github.com/liliangshan/liliangshan.openapi-compatible-copilot) — VS Code 扩展，支持多 AI 提供商和远程办公
- [llsoai-websocket](https://github.com/liliangshan/llsoai-websocket) — WebSocket 服务的参考实现
- [托管服务（中国大陆）](https://oai.hlwidc.com)
- [托管服务（海外）](https://oai.zhineng.dev)

> 🔒 **隐私声明** — 使用我们的托管服务时，我们不会存储或备份您的任何数据。

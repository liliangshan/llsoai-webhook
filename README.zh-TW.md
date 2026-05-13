# LLS OAI Webhook 服務

為 [LLS OAI](https://github.com/liliangshan/liliangshan.openapi-compatible-copilot) 擴展遠端辦公（Remote Work）模組提供 Webhook 服務的參考實現應用。

## 📡 遠端辦公與 Webhook

[LLS OAI 擴展](https://github.com/liliangshan/liliangshan.openapi-compatible-copilot) 的 Remote Work 模組支援兩種通道與遠端伺服器通訊：

- **WebSocket** — 即時雙向通訊，適合需要即時互動的場景
- **Webhook** — HTTP 回呼模式，適合伺服器推送和事件轉發

本專案是 Remote Work 模組 **Webhook 通道** 的開源參考實現，展示了如何接收來自 LLS OAI 擴展的 `server.chat_message` 事件請求，並處理返回的 `model.*` 生命週期事件。

## 🚀 快速開始

### 建構

```bash
cd email
./build-linux-amd64.sh
```

### 設定

在 LLS OAI 擴展的 Remote Work 設定中：

1. 啟用 **Webhook** 通道
2. 設定 Webhook URL 為本服務位址（如 `https://your-server.com/webhook`）
3. 儲存設定後，擴展將自動向該位址發送和接收事件

## 📖 協定說明

服務遵循 LLS OAI Remote Work 協定：

| 事件類型 | 方向 | 說明 |
|---------|------|------|
| `server.chat_message` | → 服務端 | 擴展發送給伺服器，包含 prompt 和 requestId |
| `model.*` | ← 服務端 | 伺服器回應，包含請求開始、串流輸出、工具呼叫、完成、錯誤等事件 |

所有事件使用 `requestId` 進行請求-回應關聯，確保事件流轉的完整性。

## 🤝 歡迎貢獻

我們歡迎開發者為 LLS OAI 開發自己的 Webhook 應用！無論是：

- 🔧 **功能擴展** — 添加認證、日誌、分析等功能
- 🌐 **協定適配** — 對接不同的後端服務或 AI 提供商
- 📊 **監控整合** — 與監控系統、日誌服務整合
- 🔒 **安全增強** — 添加 SSL/TLS、IP 白名單等安全特性

請隨時提交 Pull Request 或 Issue，分享你的實現！

## 📚 相關資源

- [LLS OAI 擴展](https://github.com/liliangshan/liliangshan.openapi-compatible-copilot) — VS Code 擴展，支援多 AI 提供商和遠端辦公
- [llsoai-websocket](https://github.com/liliangshan/llsoai-websocket) — WebSocket 服務的參考實現
- [託管服務（中國大陸）](https://oai.hlwidc.com)
- [託管服務（海外）](https://oai.zhineng.dev)

> 🔒 **隱私聲明** — 使用我們的託管服務時，我們不會儲存或備份您的任何資料。

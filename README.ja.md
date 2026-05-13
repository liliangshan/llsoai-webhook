# LLS OAI Webhook サービス

[LLS OAI](https://github.com/liliangshan/liliangshan.openapi-compatible-copilot) 拡張機能のリモートワーク（Remote Work）モジュール向けにWebhookサービスを提供する参照実装アプリケーションです。

## 📡 リモートワークとWebhook

[LLS OAI拡張機能](https://github.com/liliangshan/liliangshan.openapi-compatible-copilot)のRemote Workモジュールは、リモートサーバーと通信するための2つのチャネルをサポートしています：

- **WebSocket** — リアルタイム双方向通信、即時的な対話が必要なシナリオに適しています
- **Webhook** — HTTPコールバックモード、サーバーのプッシュやイベント転送に適しています

このプロジェクトはRemote Workモジュールの **Webhookチャネル** のオープンソース参照実装です。LLS OAI拡張機能から `server.chat_message` イベントリクエストを受け取り、返される `model.*` ライフサイクルイベントを処理する方法を示しています。

## 🚀 クイックスタート

### ビルド

```bash
cd email
./build-linux-amd64.sh
```

### 設定

LLS OAI拡張機能のRemote Work設定で：

1. **Webhook** チャネルを有効にします
2. Webhook URLをこのサービスのアドレスに設定します（例：`https://your-server.com/webhook`）
3. 設定を保存すると、拡張機能は自動的にこのアドレスにイベントを送信および受信します

## 📖 プロトコル説明

このサービスはLLS OAI Remote Workプロトコルに従います：

| イベントタイプ | 方向 | 説明 |
|-------------|------|------|
| `server.chat_message` | → サーバー | 拡張機能がサーバーに送信、promptとrequestIdを含む |
| `model.*` | ← サーバー | サーバー応答、リクエスト開始、ストリーミング出力、ツール呼び出し、完了、エラーなどを含む |

すべての 이벤트는 `requestId` を使用してリクエスト-レスポンスの相関を行い、イベントフローの完全性を確保します。

## 🤝 コントリビューションを歓迎します

LLS OAI用のWebhookアプリケーションを開発した開発者を歓迎します！例えば：

- 🔧 **機能拡張** — 認証、ログ、分析などの追加
- 🌐 **プロトコル適応** — さまざまなバックエンドサービスやAIプロバイダーへの接続
- 📊 **モニタリング統合** — モニタリングシステムやログサービスとの統合
- 🔒 **セキュリティ強化** — SSL/TLS、IPホワイトリストなどの追加

実装を共有するために、Pull RequestやIssueを自由提出してください！

## 📚 関連リソース

- [LLS OAI拡張機能](https://github.com/liliangshan/liliangshan.openapi-compatible-copilot) — 複数のAIプロバイダーとリモートワークをサポートするVS Code拡張機能
- [llsoai-websocket](https://github.com/liliangshan/llsoai-websocket) — WebSocketサービスの参照実装
- [ホストサービス（中国本土）](https://oai.hlwidc.com)
- [ホストサービス（海外）](https://oai.zhineng.dev)

> 🔒 **プライバシーに関する声明** — ホスト型サービスを使用する場合、私たちはあなたのデータを保存またはバックアップしません。

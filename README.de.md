# LLS OAI Webhook-Dienst

Eine Referenzimplementierung einer Webhook-Dienstanwendung für das Remote-Work-Modul der [LLS OAI](https://github.com/liliangshan/liliangshan.openapi-compatible-copilot) Erweiterung.

## 📡 Remote Work und Webhook

Das Remote Work-Modul der [LLS OAI Erweiterung](https://github.com/liliangshan/liliangshan.openapi-compatible-copilot) unterstützt zwei Kanäle für die Kommunikation mit einem Remote-Server:

- **WebSocket** — Echtzeit bidirektionale Kommunikation, geeignet für Szenarien, die sofortige Interaktion erfordern
- **Webhook** — HTTP-Callback-Modus, geeignet für Server-Push und Ereignisweiterleitung

Dieses Projekt ist eine Open-Source-Referenzimplementierung des **Webhook-Kanals** des Remote Work-Moduls. Es zeigt, wie `server.chat_message`-Ereignisanfragen von der LLS OAI-Erweiterung empfangen und die zurückgegebenen `model.*`-Lebenszyklusereignisse verarbeitet werden.

## 🚀 Schnellstart

### Erstellung

```bash
cd email
./build-linux-amd64.sh
```

### Konfiguration

In den Remote Work-Einstellungen der LLS OAI-Erweiterung:

1. Aktivieren Sie den **Webhook**-Kanal
2. Setzen Sie die Webhook-URL auf die Adresse dieses Dienstes (z.B. `https://your-server.com/webhook`)
3. Nach dem Speichern der Einstellungen sendet und empfängt die Erweiterung automatisch Ereignisse von/zu dieser Adresse

## 📖 Protokollbeschreibung

Der Dienst folgt dem LLS OAI Remote Work-Protokoll:

| Ereignistyp | Richtung | Beschreibung |
|-------------|----------|---------------|
| `server.chat_message` | → Server | Die Erweiterung sendet an den Server, enthält Prompt und requestId |
| `model.*` | ← Server | Serverantwort, enthält Anforderungsstart, Streaming-Ausgabe, Tool-Aufrufe, Abschluss, Fehler usw. |

Alle Ereignisse verwenden `requestId` für die Anforderungs-Antwort-Zuordnung, um die Vollständigkeit des Ereignisflusses zu gewährleisten.

## 🤝 Beiträge willkommen

Wir begrüßen Entwickler, die eigene Webhook-Anwendungen für LLS OAI entwickeln! Ob:

- 🔧 **Funktionserweiterungen** — Hinzufügen von Authentifizierung, Protokollierung, Analysen usw.
- 🌐 **Protokollanpassung** — Integration mit verschiedenen Backend-Diensten oder KI-Anbietern
- 📊 **Monitoring-Integration** — Integration mit Überwachungs- und Protokollierungsdiensten
- 🔒 **Sicherheitsverbesserungen** — Hinzufügen von SSL/TLS, IP-Whitelists usw.

Bitte zögern Sie nicht, Pull Requests oder Issues einzureichen, um Ihre Implementierung zu teilen!

## 📚 Zugehörige Ressourcen

- [LLS OAI Erweiterung](https://github.com/liliangshan/liliangshan.openapi-compatible-copilot) — VS Code Erweiterung mit Unterstützung für mehrere KI-Anbieter und Remote Work
- [llsoai-websocket](https://github.com/liliangshan/llsoai-websocket) — Referenzimplementierung des WebSocket-Dienstes
- [Gehosteter Dienst (Festlandchina)](https://oai.hlwidc.com)
- [Gehosteter Dienst (International)](https://oai.zhineng.dev)

> 🔒 **Datenschutzerklärung** — Bei Nutzung unseres gehosteten Dienstes speichern oder sichern wir keine Ihrer Daten.

# E-Mail-Versanddienst

Dieser in Go geschriebene HTTP-Dienst empfängt signierte Webhook-Anfragen und sendet E-Mails über SMTP.

## Dokumentationssprachen

- [English](README.md)
- [简体中文](README.zh-CN.md)
- [繁體中文](README.zh-TW.md)
- [日本語](README.ja.md)
- [한국어](README.ko.md)
- [Français](README.fr.md)

## Startoptionen

Der Dienst verwendet keine Konfigurationsdatei. Die gesamte Konfiguration wird über Befehlszeilenoptionen übergeben.

Erforderliche Optionen:

- `-webhook-secret`: HMAC-Signaturgeheimnis des Webhooks. Es ist auch das token, das der Client zum Erzeugen der Signatur verwendet.
- `-smtp-host`: SMTP-Serverhost.
- `-smtp-from`: Absenderadresse.
- `-mail-to`: feste Empfänger. Mehrere Adressen werden durch Kommas getrennt.

Häufige optionale Optionen:

- `-http-address`: HTTP-Listenadresse. Standardwert: `:8080`.
- `-smtp-port`: SMTP-Serverport. Standardwert: `587`.
- `-smtp-username`: SMTP-Benutzername.
- `-smtp-password`: SMTP-Passwort.
- `-smtp-use-tls`: ob TLS aktiviert wird. Standardwert: `true`. Port `465` verwendet implizites TLS, andere Ports verwenden STARTTLS.
- `-mail-cc`: feste CC-Empfänger. Mehrere Adressen werden durch Kommas getrennt.
- `-mail-bcc`: feste BCC-Empfänger. Mehrere Adressen werden durch Kommas getrennt.
- `-mail-language`: Sprache für E-Mail-Betreff und feste Textlabels. Standardwert: `en`. Unterstützte Werte: `zh-cn`, `en`, `zh-tw`, `ja`, `ko`, `fr`, `de`.

## Startbeispiel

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
  -mail-language 'de'
```

## Anfragebeispiel

Endpunkt: `POST /send`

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
      "text": "Ereignistext",
      "deliveryAttempt": 1
    }
  }'
```

Der Dienst erstellt den E-Mail-Inhalt automatisch:

- Der Betreff wird durch `-mail-language` gesteuert.
- Der Text enthält Webhook-Informationen, Arbeitsbereichsordner und den Ereignistext aus `payload.text`.
- Wenn `payload.text` fehlt, liest der Dienst aus Kompatibilitätsgründen `payload.message`.

## Webhook-Prüfung

Die folgenden Header sind erforderlich:

- `Content-Type`: muss `application/json` sein.
- `Webhook-Id`: erforderlich.
- `Webhook-Event`: erforderlich.
- `Webhook-Timestamp`: Zeitstempel in Sekunden, innerhalb von fünf Minuten um die aktuelle Zeit.
- `Webhook-Signature`: Format `t=timestamp,v1=hmac-signature`.

Signaturalgorithmus:

```text
signed payload = Webhook-Timestamp + "." + raw request body
signature = HMAC-SHA256(signed payload, webhook-secret)
v1 = hex encoded signature
```

## Hinweise

- Die maximale Größe des Anfragekörpers beträgt ein MB.
- Port `465` verwendet implizites TLS.
- Andere Ports mit aktiviertem TLS verwenden STARTTLS.

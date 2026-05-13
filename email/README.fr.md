# Service d’envoi d’e-mails

Ce service HTTP écrit en Go reçoit des requêtes Webhook signées et envoie des e-mails via SMTP.

## Langues de la documentation

- [English](README.md)
- [简体中文](README.zh-CN.md)
- [繁體中文](README.zh-TW.md)
- [日本語](README.ja.md)
- [한국어](README.ko.md)
- [Deutsch](README.de.md)

## Options de démarrage

Le service n’utilise pas de fichier de configuration. Toute la configuration est transmise par options de ligne de commande.

Options obligatoires :

- `-webhook-secret` : secret de signature HMAC du Webhook. Il sert aussi de token utilisé par le client pour générer la signature.
- `-smtp-host` : hôte du serveur SMTP.
- `-smtp-from` : adresse e-mail de l’expéditeur.
- `-mail-to` : destinataires fixes. Séparez plusieurs adresses par des virgules.

Options courantes facultatives :

- `-http-address` : adresse d’écoute HTTP. Valeur par défaut : `:8080`.
- `-smtp-port` : port du serveur SMTP. Valeur par défaut : `587`.
- `-smtp-username` : nom d’utilisateur SMTP.
- `-smtp-password` : mot de passe SMTP.
- `-smtp-use-tls` : active ou non TLS. Valeur par défaut : `true`. Le port `465` utilise TLS implicite, les autres ports utilisent STARTTLS.
- `-mail-cc` : destinataires en copie. Séparez plusieurs adresses par des virgules.
- `-mail-bcc` : destinataires en copie cachée. Séparez plusieurs adresses par des virgules.
- `-mail-language` : langue du sujet et des libellés fixes du corps de l’e-mail. Valeur par défaut : `en`. Valeurs prises en charge : `zh-cn`, `en`, `zh-tw`, `ja`, `ko`, `fr`, `de`.

## Exemple de démarrage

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
  -mail-language 'fr'
```

## Exemple de requête

Point d’entrée : `POST /send`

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
      "text": "texte de l’événement",
      "deliveryAttempt": 1
    }
  }'
```

Le service génère automatiquement le contenu de l’e-mail :

- Le sujet est contrôlé par `-mail-language`.
- Le corps contient les informations Webhook, les dossiers de l’espace de travail et le texte d’événement de `payload.text`.
- Si `payload.text` est absent, le service lit `payload.message` pour compatibilité.

## Vérification Webhook

Les en-têtes suivants sont requis :

- `Content-Type` : doit être `application/json`.
- `Webhook-Id` : obligatoire.
- `Webhook-Event` : obligatoire.
- `Webhook-Timestamp` : horodatage en secondes, dans une fenêtre de cinq minutes autour de l’heure actuelle.
- `Webhook-Signature` : format `t=timestamp,v1=hmac-signature`.

Algorithme de signature :

```text
signed payload = Webhook-Timestamp + "." + raw request body
signature = HMAC-SHA256(signed payload, webhook-secret)
v1 = hex encoded signature
```

## Notes

- La taille maximale du corps de requête est d’un MB.
- Le port `465` utilise TLS implicite.
- Les autres ports avec TLS activé utilisent STARTTLS.

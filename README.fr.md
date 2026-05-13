# LLS OAI Service Webhook

Application de référence implémentant un service Webhook pour le module de travail à distance (Remote Work) de l'extension [LLS OAI](https://github.com/liliangshan/liliangshan.openapi-compatible-copilot).

## 📡 Travail à distance et Webhook

Le module Remote Work de [l'extension LLS OAI](https://github.com/liliangshan/liliangshan.openapi-compatible-copilot) prend en charge deux canaux pour communiquer avec un serveur distant :

- **WebSocket** — Communication bidirectionnelle en temps réel, adaptée aux scénarios nécessitant des interactions instantanées
- **Webhook** — Mode de rappel HTTP, adapté à la transmission d'événements par le serveur

Ce projet est une implémentation de référence open source du **canal Webhook** du module Remote Work, montrant comment recevoir les requêtes d'événements `server.chat_message` de l'extension LLS OAI et traiter les événements du cycle de vie `model.*` renvoyés.

## 🚀 Démarrage rapide

### Construction

```bash
cd email
./build-linux-amd64.sh
```

### Configuration

Dans les paramètres Remote Work de l'extension LLS OAI :

1. Activez le canal **Webhook**
2. Définissez l'URL Webhook sur l'adresse de ce service (par exemple `https://your-server.com/webhook`)
3. Après avoir enregistré les paramètres, l'extension enverra et recevra automatiquement des événements vers/depuis cette adresse

## 📖 Description du protocole

Le service suit le protocole LLS OAI Remote Work :

| Type d'événement | Direction | Description |
|-----------------|-----------|-------------|
| `server.chat_message` | → Serveur | L'extension envoie au serveur, contenant le prompt et requestId |
| `model.*` | ← Serveur | Réponse du serveur, contenant le début de la requête, le flux de sortie, les appels d'outils, la completion, les erreurs, etc. |

Tous les événements utilisent `requestId` pour la corrélation requête-réponse, garantissant l'intégrité du flux d'événements.

## 🤝 Bienvenue aux contributions

Nous accueillons les développeurs qui créent leurs propres applications Webhook pour LLS OAI ! Que ce soit :

- 🔧 **Extensions de fonctionnalités** — Ajout d'authentification, journalisation, analyses, etc.
- 🌐 **Adaptation de protocole** — Intégration avec différents services backend ou fournisseurs d'IA
- 📊 **Intégration de surveillance** — Intégration avec des systèmes de surveillance et de journalisation
- 🔒 **Renforcement de la sécurité** — Ajout de SSL/TLS, listes blanches d'IP, etc.

N'hésitez pas à soumettre des Pull Requests ou des Issues pour partager votre implémentation !

## 📚 Ressources connexes

- [Extension LLS OAI](https://github.com/liliangshan/liliangshan.openapi-compatible-copilot) — Extension VS Code prenant en charge plusieurs fournisseurs d'IA et le travail à distance
- [llsoai-websocket](https://github.com/liliangshan/llsoai-websocket) — Implémentation de référence du service WebSocket
- [Service hébergé (Chine continentale)](https://oai.hlwidc.com)
- [Service hébergé (International)](https://oai.zhineng.dev)

> 🔒 **Déclaration de confidentialité** — Lorsque vous utilisez notre service hébergé, nous ne stockons ni ne sauvegardons aucune de vos données.

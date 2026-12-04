# Utilisation du serveur

Ce document décrit le serveur **dans cette branche**, pas nécessairement celui
qui est actuellement en ligne. Il ne faut pas envoyer de données sensibles :
aucune authentification n'est encore en place.

## Son rôle

Le serveur Go reçoit les demandes et les dirige vers le bon traitement dans
`newMux`, dans [main.go](main.go) :

| Demande | Réponse |
|---|---|
| Navigateur sur `/` | Site HTML et fichiers du front embarqué |
| `curl` sur `/` | Version texte du cockpit, limitée à 80 colonnes |
| `GET /healthz` | État du serveur et mémoire du processus |
| WebSocket sur `/signal` | Mise en relation des navigateurs |
| `PUT /api/snapshot` | Enregistrement d'une copie JSON en mémoire |
| `GET /api/snapshot` | Lecture de cette copie JSON |

Pour les pages, le serveur choisit le texte ou le HTML principalement avec
l'en-tête `Accept`. `?format=txt` et `?format=html` permettent de forcer le
format. Les fichiers statiques, comme les scripts, ne passent pas par ce choix.

## Lancer en local

Il faut Go 1.24 ou plus et Node.js. Depuis la racine du projet :

```sh
cd web
npm install
npm run build
cd ../server
go run .
```

Le build du front remplit `server/dist`, que Go embarque dans le programme.
Le serveur écoute par défaut sur `http://localhost:8080`. En production, il
utilise les variables `IP` et `PORT` fournies par l'hébergeur.

Dans un autre terminal :

```sh
curl -s http://localhost:8080/healthz
curl -s http://localhost:8080/
curl -s 'http://localhost:8080/?format=html'
```

## Signalisation P2P

`/signal` est une connexion WebSocket, pas une page HTTP ordinaire. Le front
doit l'utiliser via y-webrtc :

1. L'explorateur et le QG se connectent au serveur de signalisation.
2. Ils s'abonnent à la même salle et échangent les informations nécessaires
   pour établir une connexion WebRTC.
3. Si cette connexion réussit, les données Yjs passent directement entre les
   navigateurs, ou par un relais TURN si celui-ci est configuré et nécessaire.

Le serveur comprend les messages JSON `subscribe`, `unsubscribe`, `publish`
et `ping` du protocole de signalisation y-webrtc. Il diffuse les messages
`publish` aux abonnés de la salle, y compris à l'expéditeur. Il ne vérifie pas
que leur contenu est réellement de la signalisation : c'est au client de
respecter ce rôle.

Limites : 200 connexions simultanées, 16 salles par connexion, 128 octets par
nom de salle et 64 Kio par message. Le serveur envoie un ping WebSocket toutes
les 25 secondes et ferme une connexion qui ne répond plus.

**État actuel :** le front [p2p.js](../web/src/lib/p2p.js) n'est pas encore
implémenté. Les tests simulent des clients WebSocket ; un essai avec les
vrais clients y-webrtc et deux appareils reste nécessaire.

## Snapshot de la check-list

Le snapshot est une copie facultative, distincte de la synchronisation P2P.
Exemple **local**, avec des données fictives :

```sh
curl -i -X PUT http://localhost:8080/api/snapshot \
  -H 'Content-Type: application/json' \
  -d '{"radio":{"present":true}}'
curl -i http://localhost:8080/api/snapshot
```

- `PUT` accepte un objet JSON valide de 64 Kio maximum et répond `204`.
- `GET` renvoie le dernier objet, ou `404` si aucun snapshot n'a été envoyé.
- Il n'y a qu'une seule copie pour tout le serveur ; le dernier `PUT` l'écrase.
- La copie est en mémoire et disparaît au redémarrage.
- La lecture et l'écriture sont **publiques, sans authentification**.

Le snapshot est prévu pour alimenter le rendu texte de curl, mais **ce lien
n'est pas encore réalisé** : `curl /` n'affiche pas la copie envoyée ici.
Le front n'envoie pas non plus de snapshot pour l'instant.

## Tests

Depuis la racine du projet :

```sh
node tests/twin-parity.mjs
(cd server && go test ./...)
```

La première commande génère les données de référence du jumeau. La seconde
teste notamment la parité Go/JS, la largeur des pages texte, la signalisation
simulée et les routes du snapshot. Pour vérifier aussi les accès concurrents :

```sh
cd server
go test -race ./...
```

Ces tests ne remplacent pas une vérification du vrai front P2P ni un essai de
WebSocket à travers le proxy de production.

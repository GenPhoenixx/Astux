# Débranchez le serveur ! — Le P2P du Cockpit Explorateur

Exigence du défi : les données échangées entre utilisateurs passent **de navigateur à navigateur**, sans passer par notre serveur. Un back-end minimal est permis (mise en relation, persistance, données de référence).

> Rapport en cours. Il couvre le socle P2P et les messages (branche `feat/p2p`). La check-list de sortie, les acquittements d'alertes et les tâches viendront s'y ajouter, avec le temps gagné, le code évité et le coût d'infrastructure.

## Ce qui passe où

| Donnée | Chemin | Le serveur la voit ? |
|---|---|---|
| Messages Explorateur ↔ QG | Yjs sur WebRTC (canal de données chiffré DTLS) | Non |
| Présence (rôle, appli ouverte ou non) | Awareness Yjs sur WebRTC | Non |
| Mise en relation (annonces, SDP, candidats ICE) | WebSocket `/signal` du serveur Go | Seulement du chiffré (voir plus bas) |
| Mesures des objets connectés | Recalculées sur chaque appareil (jumeau déterministe) | Non, rien ne circule |
| Copie de travail | IndexedDB de chaque navigateur (y-indexeddb) | Non |

Le serveur Go ne fait que trois choses : servir les fichiers, mettre les pairs en relation (`/signal`) et répondre à curl. Il ne relaie aucune mise à jour Yjs.

## Briques

- **Yjs** (CRDT) : fusion sans conflit, même quand les deux côtés écrivent hors ligne en même temps.
- **y-webrtc** : WebRTC entre appareils et BroadcastChannel entre onglets d'un même navigateur.
- **y-indexeddb** : copie complète sur chaque appareil. L'historique survit au rechargement, et un message écrit pendant une coupure part dès que les deux côtés se retrouvent.
- **Serveur de signalisation** : réécrit en Go (`server/signal.go`), compatible avec le protocole y-webrtc. Il accepte 200 connexions au maximum et des messages de 64 Ko au maximum.

Code : `web/src/lib/p2p.svelte.js`.

## Salle et chiffrement

Les deux appareils se retrouvent grâce au **code mission** : `namib` par défaut, modifiable sur l'écran d'accueil ou via `?mission=…`.

- Le serveur ne voit pas le code. La salle s'appelle `namib-<empreinte>`, l'empreinte étant tirée du SHA-256 de `astux/<code>`.
- Le code sert de mot de passe à y-webrtc. Les messages de signalisation et ceux entre onglets sont chiffrés en AES-GCM, avec une clé dérivée du code par PBKDF2.
- Un pair qui n'a pas le code ne peut ni lire la signalisation ni se connecter.

Vérification (04/12) : nous nous sommes abonnés à la salle sur `/signal`, comme le ferait un serveur curieux, puis un navigateur a envoyé le message « SECRET-123 ». Voici le seul message relayé :

```
salle vue par le serveur : namib-5829ad5b0a60f6b54b57b056
{"clients":2,"data":"B0FFUy1HQ00MmwjY+ilwmD8pLud4TFB1Yp4m6/u8UBuJG7z8nm8g6tp5...","topic":"namib-…","type":"publish"}
code mission visible   : false
« announce » en clair  : false
texte du message vu    : false
```

## Tests de bout en bout (04/12)

Test réalisé avec deux Chromium séparés, donc sans BroadcastChannel commun, contre le binaire Go de production :

| Scénario | Résultat |
|---|---|
| Explorateur et QG, même code | « QG en direct ● · liaison directe WebRTC » des deux côtés |
| Message QG → explorateur, puis réponse | Reçu des deux côtés |
| Le QG ferme, l'explorateur écrit, le QG revient | Message rattrapé, historique conservé (IndexedDB) |
| Troisième navigateur avec un autre code | Ne voit ni les messages ni l'explorateur |
| Deuxième onglet du même navigateur | Synchronisé (« même navigateur ») |
| 130 messages envoyés d'affilée | 100 gardés de chaque côté (de m30 à m129) |

## Limites

- **Un pair seul ne synchronise rien** : il faut que les deux appareils soient en ligne en même temps à un moment donné. Rien n'est perdu entre-temps, car chacun garde sa copie.
- **Pas de relais TURN** : si un réseau bloque l'UDP (certains réseaux d'école ou d'entreprise), il n'y a pas de lien direct. Parade pour la démo : partage de connexion 4G. Ajouter un TURN ferait passer les données (chiffrées) par un serveur tiers.
- **STUN public** (`stun.l.google.com`) : il ne voit aucune donnée, seulement l'adresse IP publique de chaque appareil.
- **Confiance totale dans la salle** : quiconque a le code mission peut lire et écrire. Il n'y a ni modération ni authentification forte. Les champs reçus sont filtrés et bornés (rôle connu, texte de 500 caractères au plus), et l'affichage passe par Svelte, sans HTML.
- **Code par défaut** : tous les visiteurs qui gardent `namib` partagent la même salle. C'est voulu pour que le jury se retrouve sans rien taper. Une vraie mission utiliserait un code propre.
- **Persistance** : uniquement dans les navigateurs. Si l'on vide les données du site sur tous les appareils, l'historique disparaît.
- **Développement en http sur le réseau local** : sans contexte sécurisé, `crypto.subtle` n'existe pas, donc la salle est en clair (`namib-clair-<code>`) et non chiffrée. Le site en ligne est en HTTPS et n'est pas concerné.

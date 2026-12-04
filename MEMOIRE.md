# Prends tes ailes ! — Consommation mémoire du Cockpit Explorateur

Exigence du défi : tout le code reste sous **300 Mo** pendant la visite du site.
Notre cible interne : **< 200 Mo** au total (serveur + onglet), pour garder 100 Mo de marge.

## Mesures

| Date / heure | Version | Poste | Mesure | Cible | Outil |
|---|---|---|---|---|---|
| 03/12 ~20h30 | phase 1 (squelette) | Serveur Go en conteneur, au repos | **7,1 MiB** / 300 MiB (2,4 %), 5 PIDs | ≤ 20 Mo | `docker stats --no-stream` |
| 03/12 ~20h55 | phase 1 (squelette) | Serveur Go en conteneur, RSS vu de l'intérieur | **9,6 MiB** (tas Go 0,4 MiB, sys 8,0 MiB, 3 goroutines) | ≤ 20 Mo | `/healthz` |
| 03/12 ~20h20 | phase 1 (squelette) | Serveur Go hors Docker (RSS) | 13,8 MiB (tas Go 1,3 MiB) | ≤ 20 Mo | `/healthz` |
| 03/12 ~20h20 | phase 1 (squelette) | Bundle JS initial | 37,5 Ko (14,9 Ko gzip) | ≤ 60 Ko gzip | `vite build` |
| 04/12 ~02h | feat/tagq (balises Tag-Q) | Bundle JS initial | 46,7 Ko (18,8 Ko gzip) | ≤ 60 Ko gzip | `vite build` |
| 04/12 ~05h | feat/balises-oryx (balises B1-B6 + station) | Bundle JS initial | 49,0 Ko (19,6 Ko gzip) | ≤ 60 Ko gzip | `vite build` |
| 04/12 ~05h30 | feat/robots-bracelet (5 objets + mode démo) | Bundle JS initial | 55,3 Ko (22,0 Ko gzip) | ≤ 60 Ko gzip | `vite build` |
| 04/12 ~05h30 | feat/robots-bracelet | Serveur Go hors Docker (RSS) | 12,3 MiB | ≤ 20 Mo | `/healthz` |
| 04/12 ~07h | feat/p2p (socle P2P + messages) | Bundle JS initial | 68,8 Ko (27,2 Ko gzip) | ≤ 60 Ko gzip | `vite build` |
| 04/12 ~07h | feat/p2p | Bibliothèques P2P, chargées au choix du rôle | Yjs 29,3 + y-webrtc 32,9 + y-indexeddb 1,2 Ko gzip | hors bundle initial | `vite build` |
| 04/12 ~07h | feat/p2p | Serveur Go hors Docker (RSS), après le test P2P à 3 navigateurs | 14,9 MiB | ≤ 20 Mo | `/healthz` |
| | | Serveur sous charge (50 onglets + 50 curl) | à mesurer | ≤ 60 Mo | `docker stats` + `hey` |
| | | Tas JS de l'onglet après 30 min | à mesurer | ≤ 40 Mo, stable | DevTools → Memory |
| | | Onglet complet | à mesurer | ≤ 150 Mo | Chrome, Shift+Échap |

Commande de preuve :
```sh
docker run --rm --memory=300m -p 8080:8080 cockpit
docker stats --no-stream
```
Sortie (phase 1) :
```
CONTAINER ID   NAME            CPU %     MEM USAGE / LIMIT   MEM %     NET I/O           BLOCK I/O   PIDS
151be60d9304   jovial_leakey   0.00%     7.145MiB / 300MiB   2.38%     10.7kB / 44.1kB   0B / 0B     5
```

> Pourquoi 7,1 MiB dans Docker contre 13,8 MiB hors Docker ? `docker stats` mesure le
> cgroup (mémoire réellement utilisée, hors cache de pages), alors que le RSS compte aussi
> les pages partagées du binaire. Les deux chiffres sont honnêtes ; on cite les deux.

## Techniques déjà en place

1. **Un seul binaire Go**, front embarqué (`embed.FS`) : pas de Node ni de serveur web en production.
2. **Image `scratch`** : le conteneur ne contient que le binaire (aucun shell, aucune libc).
3. **`GOMEMLIMIT=200MiB`** dans l'image : le ramasse-miettes Go se resserre avant la limite.
4. **Timeouts HTTP et en-têtes plafonnés** (`MaxHeaderBytes` 16 Ko) : pas d'accumulation de connexions lentes.
5. **Jumeau numérique calculé, jamais stocké** : aucune série en mémoire, ni côté serveur ni côté client.
6. **Une seule horloge globale** côté front (`clock.svelte.js`), arrêtée quand plus aucune vue ne l'utilise.
7. **Svelte 5 sans kit UI**, icônes SVG inline, deux polices IBM Plex auto-hébergées (5 fichiers woff2, sous-ensemble latin, 89 Ko au total) : bundle de 30 Ko gzip avec les cinq objets du jumeau et le simulateur.
8. **P2P chargé à la demande** : Yjs, y-webrtc et y-indexeddb (63 Ko gzip) arrivent par `import()` au choix du rôle ; l'écran d'accueil ne les charge pas.
9. **État P2P borné** : 100 messages au maximum dans le `Y.Array` (les plus anciens sont supprimés dans la même transaction), copies exposées aux vues en `$state.raw` (objets figés, pas de proxy profond), 8 connexions WebRTC au maximum par pair, document Yjs détruit (WebRTC, WebSocket, IndexedDB, awareness) quand on change de rôle.

## À venir (phases 2 à 4)

- Mesure sous charge (`hey -n 5000 -c 50`), avant / après.
- Deux heap snapshots à 30 min d'intervalle (la mémoire ne doit pas croître).
- Vues et Leaflet chargés via `import()`, détruits en quittant la vue.
- `Y.Array` des alertes tronqué à 50 (les messages sont déjà limités à 100), 200 WebSocket max sur `/signal`.

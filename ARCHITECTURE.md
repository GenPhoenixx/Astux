# Architecture — Cockpit Explorateur (Nuit de l'Info 2026)

## 1. Vue d'ensemble

Nous livrons une seule application, le **Cockpit Explorateur**. Elle répond à la fois au sujet national et aux 4 défis, grâce à un serveur Go minimal, un front Svelte et une synchronisation P2P entre navigateurs.

| Défi | Exigence clé | Notre réponse |
|---|---|---|
| Prends tes ailes ! (Red Bull) | < 300 Mo de mémoire pendant la visite | Binaire Go (~15 Mo), front Svelte, buffers de taille fixe, preuve sous Docker `--memory=300m` |
| Débranchez le serveur ! (AXOPEN) | Données entre utilisateurs en P2P, back-end minimal | Yjs + WebRTC entre Explorateur et QG ; le serveur ne fait que la signalisation |
| Ctrl+Alt+Lab (EPSI) | Objet connecté imaginaire sous forme de jumeau numérique | Station météo Oryx et balises GPS (position + batterie), simulées par une fonction déterministe |
| curl-moi ça (Niort Tech) | Version texte de 80 colonnes pour curl | Le serveur Go détecte curl et rend le même cockpit en `text/plain` |

**Principes directeurs**
1. Une seule base de code et une seule démo : chaque défi est une facette du même produit.
2. Les mesures sont calculées, jamais transmises : le jumeau est une fonction du temps, identique en Go et en JS.
3. Les données saisies voyagent en P2P : le serveur ne les lit jamais, sauf un instantané de persistance facultatif.
4. La sobriété est la règle par défaut : chaque choix est justifié en mémoire et documenté pour le jury Red Bull.
5. L'interface reste lisible même en état de fatigue : gros contrastes, 3 niveaux d'alerte, une seule action principale par écran.

## 2. Architecture et flux de données

```
 ┌────────────────────────────┐   Yjs en WebRTC (P2P)    ┌────────────────────────────┐
 │ Navigateur EXPLORATEUR     │◄════════════════════════►│ Navigateur QG (Star Command)│
 │ Svelte : cockpit, sortie   │ check-list, tâches,      │ Svelte : suivi en direct    │
 │ twin.js : mesures calculées│ alertes, messages        │ twin.js : mesures calculées │
 │ Yjs + IndexedDB local      │                          │ Yjs + IndexedDB local       │
 └─────────────┬──────────────┘                          └──────────────┬─────────────┘
               ┆ signalisation                                          ┆ signalisation
               ┆ + snapshot (option)                                    ┆
               ▼                                                        ▼
        ┌──────────────────────────────────────────┐         ┌─────────────────────┐
        │ Serveur Go (un binaire)                  │ ◄─GET /─│ Jury : curl         │
        │ fichiers du front · /signal              │         │ text/plain, 80 col. │
        │ rendu texte 80 col. · /api/snapshot      │         └─────────────────────┘
        │ twin.go : même formule que twin.js       │
        └──────────────────────────────────────────┘
```

Il n'y a que trois types de flux :
- les données saisies circulent en P2P entre les navigateurs ;
- la signalisation passe par le serveur, uniquement pour que les pairs se trouvent ;
- le serveur envoie du texte à curl.

Le serveur ne relaie jamais le contenu Yjs. Les mesures du jumeau ne circulent sur aucun lien : chaque côté les recalcule.

## 3. Stack technique

| Brique | Choix | Rôle | Défi |
|---|---|---|---|
| Serveur | Go 1.24+ (1.27 en local), `net/http` + `gorilla/websocket` | Statique, signalisation WebRTC, rendu curl, snapshot | Red Bull, curl, AXOPEN |
| Front | Svelte 5 + Vite, sans kit UI | Cockpit, check-list, carte, vue QG | Sujet, Red Bull |
| Synchro P2P | Yjs + y-webrtc | Documents partagés Explorateur ↔ QG, fusion sans conflit | AXOPEN |
| Stockage local | y-indexeddb | Copie complète chez chaque pair, fonctionnement hors ligne | AXOPEN |
| Carte | Leaflet chargé à la demande, zoom et cache bornés | Position, itinéraire, hélisurfaces | Sujet |
| Capteurs du téléphone | `navigator.vibrate`, Geolocation | Alertes, position | Sujet |
| Jumeau | `twin.js` + `twin.go`, même formule | Mesures réalistes sans matériel | EPSI, curl, AXOPEN |
| Déploiement | alwaysdata (offre gratuite, « programme utilisateur » : le binaire Go seul) ; Docker `scratch` en local pour la preuve `--memory=300m` | URL publique toujours allumée, 256 Mo de RAM | curl, Red Bull |

**Repli si personne ne maîtrise Go :** `node:http` + `ws`, le serveur de signalisation de y-webrtc et un rendu texte en JS. Cela coûte environ 40 Mo de plus, ce qui reste très loin de 300 Mo.

**À proscrire :** framework back lourd, base de données côté serveur, bibliothèque de graphiques complète (les mini-courbes sont dessinées en SVG à la main), plus de deux familles de polices (le design utilise IBM Plex Sans Condensed et IBM Plex Mono, auto-hébergées), polices chargées depuis un CDN.

## 4. Serveur Go

Le serveur a trois rôles : servir le front, mettre les pairs en relation et répondre à curl. Il ne relaie aucune donnée saisie.

| Route | Méthode | Réponse | Notes |
|---|---|---|---|
| `/` et toutes les pages | GET | HTML du front, ou texte 80 colonnes pour un client terminal | Négociation via `Accept` / `User-Agent` |
| `/assets/*` | GET | Fichiers Vite, `Cache-Control: immutable` | Embarqués via `embed.FS` |
| `/signal` | WebSocket (GET) | Signalisation y-webrtc (subscribe/publish par salle) | 200 connexions max, messages de 64 Ko max |
| `/api/snapshot` | PUT / GET | Dernier instantané JSON de la check-list | Facultatif, en mémoire, objet JSON plafonné à 64 Ko |
| `/demo` | POST | Simulation partagée pour curl (`evenement=serpent`…), répond par le cockpit texte simulé | Réglage de démo du jumeau, en mémoire, 8 min, corps ≤ 1 Ko |
| `/api/demo` | GET / POST | Même simulation pour le site (JSON `{kind, offset, until}`) | Relu toutes les 10 s par le site |
| `/healthz` | GET | `ok` + RSS du processus | Sert aussi de preuve mémoire |
| `/help` | GET | Aide en texte sur les routes curl | Pour le jury Niort Tech |

**Détection du client terminal**, dans cet ordre :
1. `?format=txt` ou `?format=html` force le rendu (pratique pour les tests).
2. Si `Accept` contient `text/html`, c'est un navigateur : on renvoie le HTML.
3. Sinon, on renvoie le texte. C'est le cas de `curl/`, `Wget/`, `HTTPie/` et `xh/` : un client qui ne demande pas de HTML n'en veut pas.

Toujours envoyer `Vary: Accept, User-Agent`.

```go
func wantsText(r *http.Request) bool {
    switch r.URL.Query().Get("format") {
    case "txt":  return true
    case "html": return false
    }
    if strings.Contains(r.Header.Get("Accept"), "text/html") { return false }
    return true
}

func root(w http.ResponseWriter, r *http.Request) {
    w.Header().Set("Vary", "Accept, User-Agent")
    if wantsText(r) {
        w.Header().Set("Content-Type", "text/plain; charset=utf-8")
        renderTerminal(w, r.URL.Path, time.Now()) // même jumeau que le front
        return
    }
    serveSPA(w, r)
}
```

**Signalisation :** le serveur reproduit le protocole du serveur Node de y-webrtc (messages `subscribe`, `unsubscribe`, `publish`, `ping`). Les messages `publish` sont diffusés aux abonnés de la salle, y compris à l'expéditeur, et reçoivent le champ `clients` attendu par y-webrtc. Les salles et les connexions sont nettoyées à la déconnexion. Limites : 200 connexions simultanées, 16 salles et 128 octets par nom de salle, 64 Ko par message. Un ping WebSocket part toutes les 25 s ; une connexion sans pong est fermée après 55 s. Le serveur ne relaie que les messages de signalisation (annonces, SDP et candidats ICE), jamais les mises à jour Yjs.

**Snapshot :** `PUT /api/snapshot` accepte uniquement un objet JSON valide de 64 Ko maximum et répond `204`. `GET` renvoie le dernier objet ou `404` avant le premier envoi. La copie est volatile et partagée uniquement par les requêtes servies par ce processus Go ; elle disparaît au redémarrage.

**Garde-fous mémoire :** `GOMEMLIMIT=200MiB`, `http.MaxBytesReader` sur les corps de requête, 200 connexions WebSocket au maximum, timeouts HTTP.

## 5. Front Svelte

L'utilisateur choisit son rôle à l'ouverture : **Explorateur** ou **QG**. Les deux partagent les mêmes documents Yjs dans la salle `namib-<code mission>`.

| Vue | Rôle | Contenu | Chargement |
|---|---|---|---|
| Cockpit | Explorateur | Alerte en tête, puis widgets dépliables : station météo (mesures, courbe 24 h), balises GPS, sortie, messages QG | Immédiat |
| Carte | Explorateur, QG | Position du téléphone, balises GPS (position + batterie), itinéraire, camp, hélisurfaces | À la demande |
| Sortie | Explorateur | Durée + difficulté → check-list générée, état des balises GPS (distance au sac, batterie), verdict prêt / pas prêt | À la demande |
| Tâches | Explorateur, QG | Protocoles médicaux, maintenance, récurrence, statut fait / en retard | À la demande |
| Star Command | QG | Alertes non acquittées, check-list en direct, messages, carte et balises, station météo | À la demande |

**Documents Yjs partagés (P2P)**, dans `lib/p2p.svelte.js` (extension imposée par Svelte 5, comme `clock.svelte.js`)
- `messages` : `Y.Array` limité aux 100 derniers messages `{id, de, texte, t}` (`de` = `explorateur` ou `qg`, `t` en secondes Unix, texte de 500 caractères au plus). Fait.
- `checklist` : `Y.Map`, objet → `{présent, vérifiéPar, heure}`
- `tasks` : `Y.Array` de tâches, avec état et horodatage
- `alerts` : `Y.Array` d'alertes, que l'un ou l'autre des pairs peut acquitter

**Salle, chiffrement et présence (P2P)**
- Code mission : `?mission=…` dans l'URL, sinon le dernier code utilisé, sinon `namib`. Il est modifiable sur l'écran de choix du rôle (minuscules, chiffres et tirets, 32 caractères au plus).
- Salle vue par le serveur : `namib-<empreinte>`, soit les 12 premiers octets du SHA-256 de `astux/<code>`. Le code sert de mot de passe à y-webrtc, qui chiffre la signalisation et les messages entre onglets (AES-GCM, clé dérivée par PBKDF2). Le serveur ne voit donc ni le code, ni les SDP, ni les candidats ICE. Hors contexte sécurisé (http autre que localhost), `crypto.subtle` n'existe pas : la salle devient `namib-clair-<code>`, sans chiffrement (cas du développement en réseau local uniquement).
- Présence par l'awareness Yjs : rôle, identifiant y-webrtc et page visible ou non. Le lien affiché est « liaison directe WebRTC », « même navigateur » (BroadcastChannel) ou « via un autre appareil » (relais par un autre pair).
- Yjs, y-webrtc et y-indexeddb sont chargés par `import()` au choix du rôle. STUN public `stun.l.google.com:19302`, pas de TURN. 8 connexions WebRTC au maximum par pair.

**Stores locaux non partagés :** `twin` (mesures calculées à la volée), `role`, `settings`.

**Alertes, 3 niveaux :**

| Niveau | Déclencheurs | Retour |
|---|---|---|
| Info | Tâche bientôt due, orage prévu dans les 6 h | Badge discret |
| Attention | Indice de chaleur élevé, tâche en retard, balise sous 30 % ou à plus de 10 m du sac | Bandeau orange + vibration courte |
| Danger | Orage ou vent de sable imminent (station météo), serpent détecté par CH2019, malaise suspecté (bracelet), SOS | Plein écran rouge + son + vibration longue + envoi immédiat au QG |

**Télé-assistance :** le QG suit la position GPS du téléphone, les alertes et leurs acquittements, et peut écrire à l'explorateur. Le score de vigilance (test de réflexes, accéléromètre) est abandonné : concept jugé trop flou par l'équipe (4 déc.).

**Ergonomie pour un utilisateur fatigué :** texte courant ≥ 17 px, zones tactiles ≥ 44 px (64 px pour SOS et danger), mode sombre sur noir pur (économie de batterie sur OLED), une action principale par écran, appui long pour confirmer les actions irréversibles. Le cockpit n'affiche que ce qui demande une action (gestion par exception).

**Design :** thème de la maquette QG (`design/maquettes/qg.html`), appliqué à toutes les vues depuis le 4 déc. : fond bleu-gris, cartes blanches arrondies, en-têtes pastel, corail = attention, chiffres en mono. Variables et classes dans `web/src/app.css` ; référence `design/DESIGN.md`.

## 6. Jumeau numérique

Le jumeau est une fonction pure `mesure(capteur, t)`. À la même seconde, le navigateur et le serveur affichent les mêmes valeurs sans rien échanger ni stocker.

**Objets connectés imaginés (défi EPSI)**

| Objet | Mesures simulées | Usage |
|---|---|---|
| Station météo du camp « Oryx » | Température de l'air et du sol, hygrométrie, vent, pression | Cockpit, indice de chaleur, alertes orage et vent de sable |
| Balise GPS (B1 à B6, une par équipement de sortie) | Position GPS, batterie | Carte ; check-list de sortie : l'objet est-il à moins de 10 m du sac, et la balise tiendra-t-elle la durée prévue ? |
| Robot sentinelle CH2019 | Position sur la ronde, détection de serpent, batterie | Alerte Danger serpent |
| Mule QrX16 | Position, batterie, charge | Cockpit, retour automatique au camp |
| Bracelet physio | Fréquence cardiaque, température cutanée | Indice de coup de chaleur, télé-assistance |

Le sujet mentionne explicitement les robots et « quelques paramètres physiologiques » : les cinq objets restent dans le périmètre (décision du 4 déc., qui annule la réduction à deux objets). Ils ont été ajoutés un par un, dans cet ordre : balises GPS, station Oryx, puis robots et bracelet ; les cinq fonctionnent de bout en bout. Fiches détaillées pour le jury : `docs/objets.md`. Les balises GPS sont l'objet à mettre en avant devant le jury EPSI : elles répondent directement à la question du sujet « le matériel est-il présent et en état pour la durée de la sortie ? ».

**Modèle des mesures**
- Cycle jour/nuit : sinusoïde sur 24 h en heure de Namibie (UTC+2), minimum vers 3 h, maximum vers 15 h. L'air varie d'environ 20 °C la nuit à 45 °C l'après-midi, le sol monte jusqu'à 70 °C.
- Hygrométrie : évolue à l'inverse de la température, entre 5 et 25 % environ.
- Station Oryx (`station(t)` / `Station(t)`) : sol 17 à 69 °C ; vent 0 à 30 km/h, plus fort l'après-midi, direction tirée chaque heure ; rafales ≈ 1,5 × vent ; pression ≈ 1009 hPa (bruit lent sur 1 h) et tendance sur 3 h ; min / max du jour échantillonnés toutes les 10 min ; risque de coup de chaleur modéré dès 35 °C, élevé dès 41 °C.
- Bruit lent : même hash sur des fenêtres de `w` secondes (`slow`), pour les grandeurs qui varient lentement (pression).
- Bruit : hash entier déterministe de `(seed, capteur, ⌊t / 10 s⌋)`, interpolé pour éviter les sauts.
- Batteries : décharge linéaire depuis la dernière recharge, recharge solaire en journée pour le camp.
- Balises GPS (`balises(t)` / `Balises(t)`) : le sac (B1) est au camp (-24.73412, 15.29285). Avec l'explorateur, la position flotte de ±2 m. Toutes les 30 minutes, chaque objet sauf le sac a 8 % de chances d'avoir été oublié à la tente, aux panneaux ou à l'abri (30 à 55 m). Au-delà de 10 m, la balise passe en attention. La batterie perd 9 points par heure (100 % tiennent 11 h) et est rechargée selon un cycle propre à chaque balise (5 à 10 h), en entiers. Sous 30 %, la balise passe en attention. Les longitudes utilisent un nombre fixe de mètres par degré, pour éviter des calculs trigonométriques qui pourraient diverger entre Go et JS.
- Événements, prévus à l'avance par un hash : **orage** un jour sur 2,5 environ, début entre 18 h et 21 h, durée 2 h ; **vent de sable** avec 15 % de chances par fenêtre de 4 h, durée 40 min, vent de 45 à 65 km/h, et pression qui baisse de 4 hPa dans l'heure qui précède. Alertes texte : Danger si l'événement est en cours ou commence dans les 30 min, Info avant.
- CH2019 (`ch2019(t)` / `CH2019(t)`) : ronde sur un carré de 100 m autour du camp (un tour en 13 min 20 s, positions en lignes droites, sans trigonométrie), 3 h de ronde puis 1 h de recharge aux panneaux. Serpent : 5 % de chances par fenêtre de 30 min, détecté seulement en ronde, alerte Danger pendant 10 min.
- QrX16 (`qrx16(t)` / `QrX16(t)`) : départs possibles à 6 h et 17 h (70 % chacun) vers le puits (2,5 km) ou l'hélisurface (3 km) ; 45 min d'aller, 1 h de chargement (40 à 80 kg), 45 min de retour. Batterie : 14 à 18 points par heure selon la charge, recharge de 20 points par heure au camp.
- Bracelet (`bracelet(t)` / `Bracelet(t)`) : fréquence cardiaque selon l'activité du planning (sommeil, repos, marche, travail) et la chaleur de l'air, température cutanée ; risque modéré dès 115 bpm ou 37 °C, élevé dès 130 bpm ou 38 °C. Malaise : 12 % de chances par jour entre 13 h et 16 h, pendant 20 min (Danger). Batterie rechargée chaque soir à 21 h.
- **Mode démo** : `?demo=orage|sable|serpent|malaise`, dans le navigateur comme dans curl, avance l'horloge à 1 min après le début du prochain événement de ce type (`prochain(kind, t)` / `Prochain`). Navigateur et curl partent de la même seconde, donc tombent au même instant.
- **Simuler un dépassement (partagé)** : `curl -d evenement=serpent <site>/demo` (ou `orage`, `sable`, `malaise`, `stop`), ou le bouton « Simuler un dépassement » du site (`POST /api/demo`), avance l'horloge de tous les écrans au prochain événement pendant 8 min. Le serveur garde seulement ce réglage en mémoire (`server/demo.go`) ; le site le relit toutes les 10 s (`GET /api/demo`), si bien que l'action faite dans le terminal se voit sur le site, et inversement.

**Parité Go / JS :** le hash n'utilise que des entiers 32 bits (`Math.imul` et `>>> 0` en JS, `uint32` en Go), et les valeurs sont arrondies à 0,1 avant affichage. Un test compare les deux implémentations champ par champ sur 1 548 instants (2 jours serrés, 30 jours espacés, et des instants pris dans des serpents et des malaises), mode démo compris.

```js
// twin.js — même logique dans twin.go
const SEED = 2026;
function hash(a, b, c) {
  let h = Math.imul(a ^ 0x9e3779b9, 0x85ebca6b) >>> 0;
  h = Math.imul(h ^ b, 0xc2b2ae35) >>> 0;
  h = Math.imul(h ^ c, 0x27d4eb2f) >>> 0;
  return ((h ^ (h >>> 15)) >>> 0) / 4294967296; // [0, 1) — le >>> 0 final est indispensable
}
function noise(sensorId, t) {
  const k = Math.floor(t / 10), f = t / 10 - k;
  const a = hash(SEED, sensorId, k), b = hash(SEED, sensorId, k + 1);
  return a + (b - a) * f - 0.5; // [-0.5, 0.5)
}
export function airTemp(t) { // t en secondes Unix
  const h = ((t / 3600 + 2) % 24 + 24) % 24; // heure de Namibie (UTC+2)
  const day = Math.sin((2 * Math.PI * (h - 9)) / 24);
  return Math.round((32.5 + 12.5 * day + 2 * noise(1, t)) * 10) / 10;
}
```

## 7. Version terminal (curl)

`curl -sL --max-time 10 https://<notre-site>` renvoie le même cockpit en texte brut : 80 colonnes au maximum, sans HTML, et sans couleur par défaut.

Maquette (valeurs d'exemple) :

```text
================================================================================
 COCKPIT EXPLORATEUR - Mission Seul dans le Namib            jeu. 03/12 21:14
================================================================================
 MÉTÉO DU CAMP (station Oryx)
   Air        38.2 °C   [##############------]     Sol       61.5 °C
   Humidité    9 %      Vent   24 km/h NO           Pression  1008 hPa
   Indice chaleur : ATTENTION - limiter l'effort, boire régulièrement
--------------------------------------------------------------------------------
 ALERTES
   [DANGER]    21:09  Vent de sable : rafales à 70 km/h dans 20 min
   [ATTENTION] 20:55  Balise B1 (sac à dos) : batterie 18 %, il faut 30 %
--------------------------------------------------------------------------------
 BALISES GPS (6)
   B1  Sac à dos        [#-----]  18 %   avec l'explorateur   /!\ à recharger
   B4  Gourde 2         [####--]  71 %   à 34 m, tente        /!\ hors du sac
   B2 B3 B5 B6          >= 64 %          avec l'explorateur
--------------------------------------------------------------------------------
 SORTIE DE 17:00 (Dune nord, 4 h)   PAS PRÊT  [####--] 4/6
--------------------------------------------------------------------------------
 Autres vues :  curl <site>/sortie   curl <site>/taches   curl <site>/help
================================================================================
```

| Chemin | Contenu texte |
|---|---|
| `/` | Cockpit : météo, alertes (météo, serpent, santé, robots), bracelet, balises GPS en attention, robots |
| `/sortie` | Check-list complète avec verdict prêt / pas prêt |
| `/taches` | Tâches du jour, faites et en retard |
| `/meteo` | Mesures + prévision 24 h sous forme de mini-graphique ASCII |
| `/robots` | CH2019 (ronde, batterie, serpent) et QrX16 (mission, charge, retour) |
| `/sante` | Bracelet physio : fréquence cardiaque, peau, risque, courbe 24 h |
| `/demo` | Simuler un dépassement : mode d'emploi, état ; `POST` pour lancer |
| `/help` | Liste des chemins et options (`?format=txt`, `?demo=…`, `curl -d`) |

Toutes les pages acceptent `?demo=orage|sable|serpent|malaise` (voir §6, mode démo) : une ligne « MODE DÉMO » s'affiche en tête. La page `/demo` explique la simulation partagée, lancée par `curl -d evenement=serpent <site>/demo` (palier « interaction » du défi : l'état change, visible côté terminal et côté site) ; une ligne « SIMULATION » s'affiche alors en tête de toutes les pages. La racine commence par le propos de l'appli en trois lignes et se termine par la liste des commandes.

**Règles de rendu**
- Un package Go `term` fournit `line()`, `title()`, `bar(valeur, max, largeur)` et `pad()`. Les largeurs se comptent en runes et non en octets, car les lettres accentuées occupent 2 octets.
- Pas d'emoji ni de caractères à double largeur. Les barres et les cadres sont en ASCII.
- Les couleurs ANSI ne s'activent qu'avec `?color=1`.
- Les données viennent du jumeau Go et du dernier snapshot. Rien n'est inventé côté texte.
- Test : avec gawk et une locale UTF-8, `curl -sL <site> | awk 'length > 80'` ne doit rien afficher, et la réponse doit arriver en moins d'une seconde.

## 8. Budget mémoire et preuves Red Bull

L'objectif est de rester sous 200 Mo au total, serveur et onglet compris, pour garder 100 Mo de marge.

| Poste | Cible | Mesure |
|---|---|---|
| Serveur Go (RSS) au repos | ≤ 20 Mo | `/healthz`, `docker stats` |
| Serveur sous charge (50 onglets + 50 curl) | ≤ 60 Mo | `docker stats` pendant un test `hey` / `ab` |
| Tas JS de l'onglet après 30 min | ≤ 40 Mo, stable | DevTools → Memory, heap snapshot |
| Onglet complet | ≤ 150 Mo | Gestionnaire de tâches de Chrome (Shift+Échap) |
| Bundle JS initial | ≤ 60 Ko gzip | Sortie de `vite build` |

Ces valeurs sont des cibles, pas des mesures.

**Techniques à mettre en œuvre (et à citer dans le rendu)**
1. Jumeau calculé à la demande : aucun historique conservé, les mini-courbes recalculent leurs 60 derniers points.
2. Buffers bornés : `Float32Array` pour les séries, `Y.Array` tronqués (100 entrées pour les messages, 50 pour les alertes).
3. Vues et Leaflet chargés via `import()` dynamique, puis détruits quand on quitte la vue.
4. Nettoyage systématique dans `onDestroy` (`clearInterval`, `removeEventListener`, fermeture des connexions) et une seule horloge globale.
5. Carte : zoom borné, zone limitée au Namib, `keepBuffer` réduit.
6. Icônes et courbes de niveau en SVG inline, aucune image bitmap, deux polices Plex en woff2 auto-hébergées (sous-ensemble latin, 5 fichiers au maximum).
7. Serveur : front embarqué dans le binaire, `GOMEMLIMIT`, taille des corps de requête plafonnée, image Docker `scratch`.

**Preuves à fournir au jury :** exécution avec `docker run --memory=300m`, deux heap snapshots pris à 30 min d'intervalle (la mémoire ne doit pas croître), captures de `docker stats` sous charge, et une comparaison avant/après dans `MEMOIRE.md`.

## 9. Arborescence du dépôt

```text
Astux/
├── server/                 # Go — un seul binaire
│   ├── go.mod              # module `cockpit`
│   ├── main.go             # routes, négociation HTML / texte, embed du front, /healthz
│   ├── dist/               # build Vite (généré, non versionné sauf .gitkeep)
│   ├── signal.go           # signalisation y-webrtc (WebSocket)
│   ├── snapshot.go         # PUT/GET /api/snapshot, en mémoire
│   ├── demo.go             # simulation partagée : POST /demo (curl), /api/demo (site)
│   ├── twin/
│   │   ├── twin.go         # hash, bruit, air (même formule que twin.js)
│   │   ├── station.go      # station météo Oryx et événements
│   │   ├── balises.go      # balises GPS B1 à B6
│   │   ├── robots.go       # CH2019 (sentinelle) et QrX16 (mule)
│   │   ├── bracelet.go     # bracelet physio, mode démo (Prochain)
│   │   └── twin_test.go    # parité Go / JS sur 1 548 instants
│   └── term/
│       ├── render.go       # pages texte 80 colonnes (/, /sortie, /help), ?demo=
│       ├── meteo.go        # bloc météo, alertes météo, page /meteo, graphe 24 h
│       ├── robots.go       # robots, bracelet, alertes triées, /robots et /sante
│       └── helpers.go      # line, title, bar, pad (en runes)
├── web/                    # Svelte + Vite
│   ├── src/
│   │   ├── lib/
│   │   │   ├── twin.js     # jumeau numérique côté client
│   │   │   ├── p2p.svelte.js # Y.Doc, y-webrtc, y-indexeddb, salle, présence
│   │   │   ├── alerts.js   # système d'alertes 3 niveaux
│   │   │   └── clock.svelte.js # horloge globale unique (rune $state : extension .svelte.js)
│   │   ├── views/          # Cockpit, Carte, Sortie, Taches, StarCommand
│   │   ├── components/     # Widget, MiniCourbe, Alerte, BoutonGeant
│   │   └── App.svelte      # choix du rôle, routage léger
│   └── vite.config.js
├── tests/
│   └── twin-parity.mjs     # génère les valeurs JS pour twin_test.go
├── docs/
│   └── objets.md           # fiches des 5 objets connectés (défi EPSI)
├── Dockerfile              # build Vite → build Go → image scratch (preuve mémoire locale)
├── LICENSE                 # MIT
├── README.md               # lancement, démo, liens vers les défis
├── MEMOIRE.md              # rapport Red Bull
└── P2P.md                  # rapport AXOPEN : gains, coûts, limites
```

En développement : `cd web && npm run dev` (proxy Vite vers `:8080`) et `cd server && go run .`. Vite construit directement dans `server/dist`, embarqué dans le binaire via `embed.FS` (un dossier hors du module Go ne peut pas être embarqué). Le serveur écoute sur `$IP:$PORT` (défaut `:8080`), variables fournies par l'hébergeur.

## 10. Planning de la nuit et répartition

La priorité est d'avoir un site en ligne qui répond à curl **avant 21h**, puis de l'enrichir.

Répartition de l'équipe (5 personnes) :

| Rôle | Qui | Périmètre | Défis | Dossiers |
|---|---|---|---|---|
| A — Serveur | Lillian | Routes, signalisation, rendu texte, Docker, déploiement | curl, Red Bull (serveur) | `server/`, `Dockerfile` |
| B — IHM | Meriem, Anaïs | Vues Cockpit, Sortie, Tâches, Carte, composants du design « Relevé », alertes, ergonomie | Sujet, Red Bull (front) | `web/src/views`, `components` |
| C — P2P | Alexandre | Yjs, check-list de sortie, tâches, Star Command | AXOPEN, sujet | `web/src/lib/p2p.svelte.js`, vues Sortie / QG |
| D — IoT, jumeau et rendus | Martin | `twin.js` + `twin.go`, test de parité, `MEMOIRE.md`, `P2P.md`, présentation | EPSI, rapports | `twin/`, `lib/twin.js`, `*.md` |

Phases :
1. **20h – 21h · Squelette** : dépôt créé, version « hello » en ligne (HTML pour le navigateur, texte pour curl), testée depuis un autre réseau (4G).
2. **21h – 0h · Briques en parallèle** : jumeau JS + Go, cockpit branché sur le jumeau, salle Yjs synchronisée entre deux onglets, page texte `/`.
3. **0h – 2h · Intégration** : alertes reliées au jumeau, Star Command, vue Sortie avec les balises, signalisation Go en production.
4. **2h – 5h · Compléments** : carte et balises, pages texte secondaires, premières mesures mémoire.
5. **5h – 7h · Gel des fonctionnalités** : uniquement des corrections, plus les captures, `MEMOIRE.md`, `P2P.md`, le README et une répétition de la démo.
6. **Rendu** : dépôt, URL et rapports déposés pour chaque défi (heure limite à vérifier).

Un point de 5 minutes à chaque changement de phase. `main` doit toujours pouvoir être déployée, et on travaille sur des branches courtes.

## 11. Risques, limites et livrables

| Risque | Effet | Parade |
|---|---|---|
| UDP / WebRTC bloqué sur le réseau de l'école | Pas de P2P entre deux machines | STUN public, démo en partage de connexion 4G ; deux onglets d'un même navigateur se synchronisent aussi via BroadcastChannel |
| Hébergement gratuit mis en veille | Premier curl au-delà de 10 s → défi échoué | alwaysdata : programme toujours actif, pas de mise en veille (Render gratuit écarté pour cette raison : ~1 min de réveil) ; tester curl après chaque déploiement |
| Proxy anti-bot (Cloudflare…) | curl reçoit une page HTML de vérification | Pas de proxy anti-bot ; tester curl depuis un autre réseau à chaque déploiement |
| Proxy alwaysdata : WebSocket coupée après 60 s sans message | Signalisation P2P interrompue | Ping côté client toutes les 30 s au plus, reconnexion automatique |
| Divergence entre le jumeau Go et le jumeau JS | Valeurs différentes entre curl et le navigateur | Test de parité avant chaque fusion |
| Tuiles de carte indisponibles | Carte vide | Fond SVG simple du camp |

**Limites à assumer dans `P2P.md` :**
- un pair seul ne synchronise rien ;
- avec un relais TURN, les données passent par un serveur tiers ;
- pas de modération ni d'authentification forte ;
- confiance totale entre les pairs d'une même salle ;
- persistance assurée uniquement par les navigateurs.

En contrepartie : pas d'API CRUD ni de base de données, et une infrastructure qui ne coûte quasiment rien.

**Livrables par défi**
- [ ] Sujet national : URL en ligne, dépôt, README avec le parcours de démo Explorateur + QG
- [ ] Red Bull : `MEMOIRE.md` (chiffres, captures DevTools et `docker stats`, commande `--memory=300m`)
- [ ] AXOPEN : `P2P.md` (architecture, gains, coûts, limites), démo sur deux appareils
- [ ] EPSI : fiche de l'objet balise GPS (rôle, mesures, modèle), jumeau visible dans les vues Sortie et Carte
- [ ] Niort Tech : commande `curl -sL --max-time 10 <url>` dans le README, sortie d'exemple, `/help`

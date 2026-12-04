# Contexte — Nuit de l'Info 2026 · Cockpit Explorateur

## Rôle de Claude
Tu es l'assistant de développement de notre équipe pendant toute la Nuit de l'Info 2026
(du jeudi 3 décembre 2026 à 16h39 jusqu'au rendu le vendredi matin ; l'heure limite exacte est à vérifier sur nuitdelinfo.com).
Tu réponds en français. Privilégie du code simple qui marche, et assure-toi que `main` peut toujours être déployée.
L'architecture détaillée est dans `ARCHITECTURE.md` : c'est elle qui fait référence.

## Sujet national choisi
« L'assistance numérique d'un explorateur en conditions extrêmes », porté par Stéphane Lévin.
Le PDF fourni porte la mention 2018, mais l'équipe confirme que c'est bien l'un des sujets de 2026.

Contexte : un explorateur vit seul dans le désert du Namib (mission « Seul dans le Namib »). La température atteint +70 °C au sol et 47 °C dans l'air, avec une très faible hygrométrie.
Il dispose de robots : **QrX16**, une mule 4x4 qui peut le ramener au camp ou à une hélisurface, et **CH2019**, un robot sentinelle qui tourne autour du camp et détecte par exemple les serpents.
Sa vigilance baisse avec la fatigue. L'application doit donc automatiser au maximum, rester simple et lisible, et alerter clairement.

On attend une application web multi-plateforme en 3 blocs :
1. **Cockpit numérique portable**, au format smartphone : environnement, position, itinéraire, météo en temps réel et prévisions, alertes (orage imminent, serpent, risque de coup de chaleur…).
2. **Check-list, planification, suivi** : protocoles médicaux et techniques, maintenance (panneaux solaires, éoliennes, robots, systèmes de survie, camp). Avant chaque sortie, il faut vérifier que le matériel est présent et opérationnel pour la durée et la difficulté prévues (batteries chargées, bonne connectique…), le plus automatiquement possible.
3. **Télé-assistance vie** : vérifier automatiquement, via le téléphone, la vigilance et l'activité de l'explorateur, puis envoyer ces données au QG central « Star Command ».

## Défis annexes choisis (4)

| Défi | Lien | Porté par | Exigences |
|---|---|---|---|
| **Prends tes ailes !** (optimisation mémoire) | https://www.nuitdelinfo.com/defis/01a22c65-1a7a-7ec5-af15-6634b2c866b0 | Red Bull / hub isty Mantes | Tout le code doit rester sous **300 Mo de mémoire** pendant la visite du site. Le jury juge les techniques utilisées pour réduire la consommation mémoire. |
| **Débranchez le serveur !** (P2P, éco-conception) | https://www.nuitdelinfo.com/defis/01a1ef0c-f62a-700e-ba82-d70f0da6c70f | AXOPEN / hub Lyon 1 la Doua | Les données échangées entre utilisateurs passent **de navigateur à navigateur (P2P)**, sans passer par notre serveur. Un back-end minimal est permis (authentification, persistance, données de référence). Il faut une vraie partie collaborative. Stockage local conseillé (IndexedDB/OPFS). Le rendu doit présenter le temps et le code gagnés, le coût d'infrastructure et les limites (modération, persistance, confiance entre pairs). |
| **Ctrl+Alt+Lab** (IoT, jumeau numérique) | https://www.nuitdelinfo.com/defis/01a21de8-b424-7777-ba0f-f255a4769b1a | myDiL / hub EPSI Lille | Imaginer un objet connecté utile au sujet et l'intégrer au site sous forme de **jumeau numérique** qui simule des mesures réalistes, avec visualisation en temps réel. Aucun matériel n'est nécessaire. |
| **curl-moi ça** (terminal, HTTP, back-end) | https://www.nuitdelinfo.com/defis/01a22bfb-7700-71ba-8812-1cc70aa7f82b | hub Niort Tech | Le jury teste avec `curl -sL --max-time 10 https://notre-site`. curl doit recevoir une **version texte de 80 colonnes, sans HTML**, en `text/plain; charset=utf-8`, avec le même contenu et les mêmes données que le site. Le client se détecte via `User-Agent` et `Accept`, ce qui exclut un hébergement purement statique. Il faut tester avec le vrai curl, depuis un autre réseau (certains hébergeurs bloquent les clients en ligne de commande). |

## Décisions déjà prises
- **Stack** : serveur **Go** minimal (un seul binaire avec le front embarqué) + front **Svelte 5 / Vite** + **Yjs / y-webrtc / y-indexeddb** pour le P2P. Repli possible : Node sans framework si personne ne maîtrise Go.
- **Contradiction curl / P2P résolue ainsi** :
  - Les mesures du jumeau numérique sont une **fonction déterministe du temps**, implémentée à l'identique en `twin.js` et `twin.go`. Navigateur et curl affichent donc les mêmes valeurs sans aucun échange.
  - Les données saisies par les humains (check-list, tâches, alertes, messages) circulent **en P2P** entre l'appli Explorateur et l'appli QG.
  - Le serveur se limite à 3 rôles : servir les fichiers, assurer la signalisation WebRTC (`/signal`) et produire le rendu texte pour curl. Il peut aussi stocker un instantané facultatif de la check-list (`/api/snapshot`).
- **Objets connectés (EPSI)** : les **balises GPS** (B1 à B6, une par équipement de sortie) qui remontent position et batterie, affichées sur la carte et utilisées par la check-list de sortie (objet principal, fait en premier) ; la **station météo « Oryx »** du camp ; les robots **CH2019** et **QrX16** et le **bracelet physio**, que le sujet mentionne explicitement (« quelques paramètres physiologiques ») et qui restent donc dans le périmètre (décision de Martin, 4 déc., qui annule la réduction à deux objets). On les ajoute un par un, en validant chacun de bout en bout.
- **Pas de score de vigilance** : concept jugé trop flou (décision du 4 déc.). La télé-assistance passe par la position GPS, les alertes acquittées et les messages.
- **Budget mémoire visé** : moins de 200 Mo au total (serveur ≤ 20 Mo au repos, tas JS ≤ 40 Mo). Premières mesures du serveur : 7 à 10 Mo (détail dans `MEMOIRE.md`). La preuve se fait en local avec `docker run --memory=300m`.
- **Hébergement** : **alwaysdata**, offre gratuite (1 Go de disque, 256 Mo de RAM), compte `astux`, URL https://astux.alwaysdata.net. Le site est un « programme utilisateur » qui lance le binaire Go seul, sans Docker. Le serveur écoute sur `$IP:$PORT`, fournis par alwaysdata. Fly.io (carte bancaire exigée) et Render gratuit (mise en veille, environ 1 min de réveil : le curl du jury échouerait) ont été écartés. La procédure de déploiement est dans `README.md`.
- **Design** : toutes les vues (accueil, cockpit, QG) suivent le **thème de la maquette QG** (`design/maquettes/qg.html`, thème « clinique » `.qg.med`) : fond bleu-gris, cartes blanches arrondies avec ombre légère, en-têtes de carte pastel, corail = attention / danger, bleu = action. Décision de Martin du 4 déc., qui remplace l'ancienne règle « pas de cartes arrondies » de la direction « Relevé ». Les variables et classes communes sont dans `web/src/app.css` ; polices IBM Plex Sans Condensed + IBM Plex Mono auto-hébergées (`web/public/fonts`, licence OFL). Le cockpit n'affiche que ce qui demande une action. Détails : `design/DESIGN.md`.
- **Licence** : MIT (`LICENSE`). Le règlement impose une production sous licence libre et des briques libres : Go (BSD-3), Svelte, Vite et Yjs (MIT).

## Règles de travail
- Ne jamais commiter directement sur `main` : on passe par une branche courte, puis une PR relue par l'équipe. `main` doit toujours pouvoir être déployée.
- Pas de commit ni de push sans l'accord de la personne qui pilote la session.
- Pas de ligne `Co-Authored-By` ni d'autre mention d'IA dans les messages de commit et les descriptions de PR.
- Avant chaque fusion et chaque déploiement : `node tests/twin-parity.mjs && (cd server && go test ./...)`. Ce test vérifie la parité Go / JS et la limite de 80 colonnes.
- Les fichiers de contexte (`CLAUDE.md`, `ARCHITECTURE.md`, `README.md`, `MEMOIRE.md`, `P2P.md`) sont mis à jour dans la même branche que le changement qu'ils décrivent.

## État actuel (3 déc., ~22h)
- **Phase 1 « Squelette » terminée et en ligne** sur https://astux.alwaysdata.net.
  - Le serveur Go répond `/`, `/help` et `/healthz`. Il renvoie du texte 80 colonnes à curl et le front HTML au navigateur. La page `/taches` affiche pour l'instant « en construction ».
  - Phase 1 : le jumeau ne calculait que `airTemp()` (voir la ligne « Jumeau IoT » ci-dessous pour la suite).
- **Jumeau IoT (branches `feat/tagq`, `feat/balises-oryx` puis `feat/robots-bracelet`)** : les cinq objets fonctionnent de bout en bout, avec une parité Go / JS champ par champ sur 1 548 instants (dont 30 jours, et des instants pris dans des serpents et des malaises). Fiches pour le jury EPSI : `docs/objets.md`.
  - **Balises GPS B1 à B6** : `balises(t)` en JS, `Balises(t)` en Go (`server/twin/balises.go`). Conforme à ARCHITECTURE.md §6 : seuil de 10 m, alerte sous 30 %, autonomie en minutes, pas de température. curl : `/sortie` (tableau complet) et `/` (balises en attention, les autres regroupées).
  - **Station Oryx** : `station(t)` en JS, `Station(t)` en Go (`server/twin/station.go`) : air, sol, humidité, vent, rafales et direction, pression et tendance sur 3 h, min / max du jour, risque de coup de chaleur, prochain orage et prochain vent de sable. curl : `/meteo` (avec prévision ASCII sur 24 h) et `/` (bloc météo et alertes météo).
  - **CH2019** (`ch2019(t)` / `CH2019(t)`, `server/twin/robots.go`) : ronde, recharge, détection de serpent (Danger). **QrX16** (`qrx16(t)` / `QrX16(t)`) : missions puits / hélisurface, charge, heure de retour. curl : `/robots` et ligne ROBOTS de `/`.
  - **Bracelet physio** (`bracelet(t)` / `Bracelet(t)`, `server/twin/bracelet.go`) : fréquence cardiaque, peau, activité, risque, malaise (Danger). curl : `/sante` et bloc EXPLORATEUR de `/`.
  - **Mode démo** : `?demo=orage|sable|serpent|malaise` (navigateur et curl) avance l'horloge au prochain événement (`prochain()` / `Prochain()`, décalage appliqué dans `clock.svelte.js`).
  - **Simuler un dépassement** (exigé par l'EPSI ; palier « interaction » de curl-moi ça) : `curl -d evenement=serpent <site>/demo` (ou `orage`, `sable`, `malaise`, `stop`), ou le bouton « Simuler un dépassement » du site (`POST /api/demo`), avance l'horloge de tous les écrans au prochain événement pendant 8 min. Le serveur garde seulement ce réglage en mémoire (`server/demo.go`) ; le site le relit toutes les 10 s (`GET /api/demo`), si bien que l'action faite dans le terminal se voit sur le site, et inversement.
  - Côté navigateur, quatre composants de test (`web/src/components/Station.svelte`, `Balises.svelte`, `Robots.svelte`, `Bracelet.svelte`) dans le cockpit, que l'IHM remplacera.
  - Le front Svelte propose le choix du rôle (Explorateur / QG) et une vue Cockpit qui affiche la température de l'air. La vue Star Command affiche la présence de l'explorateur et les messages (voir « P2P, socle » ci-dessous).
  - Un Dockerfile multi-étapes produit une image `scratch` : 7,1 Mo sous `--memory=300m`.
- **Serveur phase 2** : signalisation y-webrtc (`/signal`) et snapshot facultatif (`/api/snapshot`) implémentés. Restent à faire : les alertes (`alerts.js` est vide), `P2P.md` (commencé) et les fiches balise GPS et station Oryx.
- **Écarts déjà intégrés dans ARCHITECTURE.md** : le hash du jumeau a besoin d'un `>>> 0` final. `clock.js` s'appelle `clock.svelte.js`, car Svelte 5 l'impose pour une rune hors composant.
- **P2P, socle (branche `feat/p2p`)** : `web/src/lib/p2p.svelte.js` (Y.Doc, y-webrtc vers `/signal`, y-indexeddb, chargés par `import()` au choix du rôle). Code mission sur l'écran de choix (`namib` par défaut, `?mission=…`) : il sert de mot de passe, la signalisation est chiffrée et le serveur ne voit qu'une empreinte du code (détail dans ARCHITECTURE.md §5). Présence (« QG en direct ● », nature du lien) et messages Explorateur ↔ QG (`Liaison.svelte`, `Messages.svelte`, dans le cockpit et dans Star Command). Testé avec deux Chromium séparés : liaison WebRTC directe, messages dans les deux sens, rattrapage après coupure, historique dans IndexedDB, isolation entre missions, plafond de 100 messages. Rapport AXOPEN commencé dans `P2P.md`.
- **Environnement local** : Go est installé dans `~/.local/go`, sans droits root (ajouter `$HOME/.local/go/bin` au `PATH`). Node 20.19. Pour utiliser Docker, l'utilisateur doit appartenir au groupe `docker`.
- **Équipe (5 personnes)** : Lillian = serveur (A), Alexandre = P2P (C), Meriem et Anaïs = IHM (B), Martin = IoT / jumeau (D). Détail dans `ARCHITECTURE.md` §10.
- **Encore inconnu** : l'heure limite de rendu.

## Prochaine étape
Phase 2, rôles A à D décrits dans `ARCHITECTURE.md` §10 :
- **A, serveur (Lillian)** : terminé — `signal.go` (`/signal`, protocole y-webrtc, 200 WebSocket au maximum, ping toutes les 25 s) et `snapshot.go` (`/api/snapshot`).
- **B, IHM (Meriem, Anaïs)** : vue Cockpit complète, composants `Jauge` et `Alerte`, `alerts.js` à 3 niveaux.
- **C, P2P (Alexandre)** : socle et messages faits (`feat/p2p`). Reste, une étape par branche : check-list de sortie partagée (coches signées « vérifiée par le QG à hh:mm »), acquittement des alertes en P2P (API pour `alerts.js`), tâches, snapshot vers curl `/sortie` et `/taches` (avec Lillian), puis `P2P.md` complet.
- **D, IoT / jumeau (Martin)** : les 5 objets, le mode démo et les fiches (`docs/objets.md`) sont faits. Reste : aider l'IHM à brancher `balises()`, `station()`, `ch2019()`, `qrx16()` et `bracelet()` dans les widgets, et les mesures mémoire de `MEMOIRE.md`.

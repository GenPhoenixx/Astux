# Cockpit Explorateur — équipe Astux, Nuit de l'Info 2026

Assistance numérique d'un explorateur seul dans le désert du Namib : un **cockpit** au format téléphone pour l'explorateur, un **tableau de bord** pour le QG « Star Command », et la même appli **en texte dans un terminal**.

- **Site** : https://astux.alwaysdata.net (navigateur → appli web ; `curl` → texte 80 colonnes)
- **Sujet** : « L'assistance numérique d'un explorateur en conditions extrêmes »
- **Défis** : [Ctrl+Alt+Lab](#ctrlaltlab--objets-connectés-et-jumeau-numérique) · [curl-moi ça](#curl-moi-ça--la-même-appli-dans-un-terminal) · [Débranchez le serveur !](#débranchez-le-serveur---pair-à-pair) · [Prends tes ailes !](#prends-tes-ailes---moins-de-300-mo)

## Essayer en deux minutes

1. Sur un téléphone, ouvrir https://astux.alwaysdata.net et choisir **Explorateur**.
2. Sur un ordinateur, ouvrir le même site et choisir **QG — Star Command** (même code mission : `namib`).
3. Les deux écrans affichent « … en ligne » : écrire un message d'un côté, il arrive de l'autre, **sans passer par notre serveur**.
4. Cliquer sur **Simuler un dépassement › Serpent** : l'alerte s'affiche sur les deux écrans (et dans le terminal).
5. Dans un terminal :
   ```sh
   curl -sL --max-time 10 https://astux.alwaysdata.net
   curl -d evenement=malaise https://astux.alwaysdata.net/demo   # l'alerte apparaît aussi sur le site
   ```

## Sujet national : ce que fait l'appli

| Bloc demandé | Notre réponse | État |
|---|---|---|
| **Cockpit portable** (environnement, météo, alertes) | Station météo du camp (air, sol, humidité, vent, pression, prévisions d'orage et de vent de sable), alerte la plus urgente en bandeau (serpent, malaise, orage, vent de sable, coup de chaleur) | En ligne |
| **Check-list avant sortie** (matériel présent, batteries suffisantes) | Une balise GPS par équipement : verdict automatique « Prêt / Pas prêt », objet oublié à plus de 10 m du sac, batterie sous 30 % | En ligne |
| **Robots** QrX16 et CH2019 | Ronde de la sentinelle et détection de serpents, missions de la mule (puits, hélisurface) | En ligne |
| **Télé-assistance** vers le QG | Bracelet physio (cœur, peau, risque, malaise), présence de l'explorateur et messages directs avec le QG | En ligne |
| Carte, tâches, planification, SOS | Prévus dans les maquettes (`design/maquettes/`) | Pas encore |

L'explorateur est fatigué : l'écran ne montre en grand que ce qui demande une action, le reste tient sur une ligne. Les mêmes données sont visibles sur le cockpit, le QG et dans le terminal.

---

## Ctrl+Alt+Lab — objets connectés et jumeau numérique

Cinq objets imaginés pour l'explorateur, simulés par un **jumeau numérique** (aucun matériel) :

| Objet | Ce qu'il mesure | Où | À quoi il sert |
|---|---|---|---|
| **Balises GPS B1 à B6** (objet principal) | Position, batterie, autonomie | Sur chaque équipement de sortie (sac, trousse, gourdes, téléphone satellite, lampe) | Vérifier automatiquement, avant de partir, que tout est dans le sac et chargé |
| **Station météo « Oryx »** | Air, sol, humidité, vent, pression | Au camp | Anticiper coup de chaleur, orage, vent de sable |
| **Robot sentinelle CH2019** | Position sur la ronde, batterie, serpents | Autour du camp | Alerter d'un serpent |
| **Mule QrX16** | Position, batterie, charge | Entre le camp, le puits et l'hélisurface | Suivre le ravitaillement |
| **Bracelet physio** | Fréquence cardiaque, température de la peau | Au poignet de l'explorateur | Repérer l'effort sous chaleur et le malaise, prévenir le QG |

- **Données crédibles** : cycle jour / nuit (air de 20 à 45 °C, sol jusqu'à 70 °C), bruit lissé sans sauts, batteries qui se déchargent et se rechargent, événements rares (orage, vent de sable précédé d'une baisse de pression, serpent, malaise).
- **Affichage en direct** : la page se recalcule chaque seconde, sans recharger.
- **Seuils** : chaque dépassement change la couleur de la carte et déclenche une alerte (Danger, Attention, Info), en bandeau en haut de l'écran.
- **Simuler un dépassement** : bouton du même nom sur le cockpit et le QG (serpent, malaise, orage, vent de sable). Il avance l'horloge du jumeau au prochain événement, pour tous les écrans pendant 8 min : l'alerte s'affiche aussitôt, et dans le terminal aussi. Variante pour un seul onglet : `?demo=serpent` dans l'adresse.
- **Astuce technique** : chaque mesure est une fonction du temps, écrite deux fois (JavaScript pour le navigateur, Go pour curl) et vérifiée identique sur 1 548 instants. Le téléphone et le terminal affichent donc les mêmes valeurs sans rien échanger.

Fiche détaillée de chaque objet (modèle, seuils, limites) : **[docs/objets.md](docs/objets.md)**.

## curl-moi ça — la même appli dans un terminal

```sh
curl -sL --max-time 10 https://astux.alwaysdata.net           # cockpit : météo, alertes, bracelet, balises, robots
curl -sL --max-time 10 https://astux.alwaysdata.net/help      # aide et liste des commandes
curl -sL --max-time 10 https://astux.alwaysdata.net/sortie    # check-list de sortie (balises B1 à B6)
curl -sL --max-time 10 https://astux.alwaysdata.net/meteo     # station Oryx et prévision 24 h en ASCII
curl -sL --max-time 10 https://astux.alwaysdata.net/robots    # CH2019 et QrX16
curl -sL --max-time 10 https://astux.alwaysdata.net/sante     # bracelet physio et courbe cardiaque 24 h
curl -sL "https://astux.alwaysdata.net/meteo?demo=orage"      # mode démo, pour cette requête seulement
curl -d evenement=serpent https://astux.alwaysdata.net/demo    # ACTION : simule un serpent pour tous
curl -d evenement=stop https://astux.alwaysdata.net/demo       # retour au temps réel
```

- **Accueil** : la racine donne le nom de l'appli, son propos en trois lignes, l'état du camp et la liste des commandes.
- **Interaction** : `curl -d evenement=… <site>/demo` change l'état du jumeau pour tout le monde. Le terminal répond par le cockpit simulé ; le site affiche la même alerte en moins de 10 s. Le bouton « Simuler un dépassement » du site fait l'inverse, visible au `curl` suivant.

- Même serveur, même adresse : un navigateur reçoit l'appli, `curl` reçoit du `text/plain; charset=utf-8` (détection par l'en-tête `Accept` ; `?format=txt` ou `?format=html` pour forcer).
- Mêmes données que le site : le serveur calcule les mesures avec le même jumeau numérique que le navigateur.
- 80 colonnes au maximum, sans HTML, en UTF-8 ; jauges, tableaux et graphes en ASCII. Un test automatique rend chaque page toutes les 7 minutes sur deux semaines simulées et échoue si une ligne dépasse 80 colonnes.
- Rien à attendre côté serveur : les pages sont calculées à la volée, sans base de données.

## Débranchez le serveur ! — pair à pair

Les messages entre l'explorateur et le QG, et leur présence, passent **de navigateur à navigateur** (WebRTC + Yjs) et restent sur chaque appareil (IndexedDB). Les mesures des objets ne circulent pas du tout : chaque appareil les recalcule.

**Justification du back-end** (un seul binaire Go de 7 Mo) :

| Route | Rôle | Voit-elle les données des utilisateurs ? |
|---|---|---|
| `/`, `/assets/…`, `/fonts/…` | Servir les fichiers de l'appli | Non |
| `/signal` | Mise en relation WebRTC (protocole y-webrtc) : aide les pairs à se trouver | Non : messages chiffrés avec une clé tirée du code mission, que le serveur ne connaît pas |
| Pages texte (`/`, `/meteo`…) pour curl | Exigé par le défi curl-moi ça | Non : seulement les mesures recalculées |
| `/healthz` | État et mémoire (défi Prends tes ailes !) | Non |
| `/demo`, `/api/demo` | Simuler un dépassement (défis EPSI et curl) : un réglage de démo du jumeau, gardé 8 min en mémoire | Non : seulement le nom de l'événement simulé |
| `/api/snapshot` | Copie de secours facultative d'une check-list, en mémoire | Prévu, pas encore utilisé par l'appli |

**Les trois questions du défi**

- **Code et temps économisés** : pas de base de données, pas d'API REST pour les messages, pas de serveur temps réel qui relaie, pas de comptes. Tout le P2P tient en 211 lignes côté navigateur (`web/src/lib/p2p.svelte.js`) et 230 côté serveur (`server/signal.go`, simple mise en relation).
- **Coût d'infrastructure** : **0 €**. Offre gratuite alwaysdata (256 Mo de RAM), aucun service payant, aucune base. Le serveur ne stocke aucun message : plus il y a d'utilisateurs, plus le travail se fait sur leurs appareils.
- **Pouvoir aux utilisateurs et limites** : chaque appareil garde sa copie complète, et un message écrit pendant une coupure part dès que les deux appareils se retrouvent ; seul qui connaît le code mission peut rejoindre la salle. Limites assumées : pas de modération, confiance totale dans la salle, il faut que les deux appareils soient en ligne en même temps pour se synchroniser, pas de relais TURN (certains réseaux bloquent le lien direct).

Rapport complet (chemins des données, chiffrement, tests de bout en bout, limites) : **[P2P.md](P2P.md)**.

## Prends tes ailes ! — moins de 300 Mo

| Mesure | Valeur | Limite du défi |
|---|---|---|
| Serveur en production (RSS, `/healthz`, 4 déc.) | **10,6 Mo** | 300 Mo |
| Serveur en conteneur limité à 300 Mo (`docker stats`, version du 3 déc.) | **7,1 Mo** | 300 Mo |

Techniques principales :
- un seul binaire Go, front embarqué, image Docker `scratch` (rien d'autre que le binaire) ;
- `GOMEMLIMIT=200MiB` : le ramasse-miettes se resserre bien avant la limite ;
- le jumeau numérique est **calculé, jamais stocké** : aucune série de mesures en mémoire, ni sur le serveur ni dans le navigateur ;
- une seule horloge pour toute l'appli, arrêtée quand plus aucune vue ne l'utilise ;
- Svelte 5 sans bibliothèque d'interface ; icônes en SVG ; deux polices en woff2, sous-ensemble latin ;
- le P2P (Yjs, WebRTC, IndexedDB) n'est chargé qu'au choix du rôle ; 100 messages gardés au maximum.

Mesures datées, méthode et techniques en détail : **[MEMOIRE.md](MEMOIRE.md)**.

---

## Pour l'équipe

### Développement
```sh
cd web && npm install && npm run build   # front -> server/dist (embarqué dans Go)
cd server && go run .                    # http://localhost:8080
cd web && npm run dev                    # (option) hot reload sur :5173, proxy vers :8080
# port 8080 déjà pris : PORT=8099 go run .  puis  API=http://localhost:8099 npm run dev
```

### Tests
```sh
node tests/twin-parity.mjs     # régénère les valeurs JS du jumeau
cd server && go test ./...     # parité Go/JS (1 548 instants) + pages texte <= 80 colonnes
```

### Déploiement (alwaysdata, offre gratuite)
Le site tourne en « programme utilisateur » : un seul binaire Go, front embarqué.
Une seule personne déploie à la fois ; on ne déploie que du code validé (pas de commit direct sur `main`).
Les étapes 1 à 4 sont enchaînées par `&&` : au premier échec, rien n'est envoyé.
```sh
export PATH=$HOME/.local/go/bin:$PATH                         # 0. Go installé sans root
node tests/twin-parity.mjs && (cd server && go test ./...) && # 1. tests : sinon on s'arrête
(cd web && npm ci && npm run build) &&                        # 2. dépendances + front -> server/dist
(cd server && CGO_ENABLED=0 GOOS=linux GOARCH=amd64 \
  go build -trimpath -ldflags "-s -w" -o cockpit .) &&        # 3. binaire statique (~7 Mo)
grep -q "MODE DÉMO" server/cockpit &&                         # 3 bis. binaire bien à jour
scp server/cockpit astux@ssh-astux.alwaysdata.net:~/cockpit.new &&   # 4. envoi
ssh astux@ssh-astux.alwaysdata.net \
  'chmod +x ~/cockpit.new && cp ~/cockpit ~/cockpit.prev && mv ~/cockpit.new ~/cockpit'
```
Piège déjà rencontré (4 déc.) : si `go` n'est pas dans le `PATH`, l'étape 3 échoue et, sans `&&`,
l'ancien `server/cockpit` part quand même. Le site redémarre alors sur l'ancienne version.
5. Administration alwaysdata, *Web > Sites* : **Redémarrer** le site.
6. Vérifier :
```sh
U=https://astux.alwaysdata.net
curl -sI $U | grep -iE '^(HTTP|content-type)'   # 200 + text/plain; charset=utf-8
curl -sL $U | LC_ALL=C.UTF-8 wc -L              # <= 80
curl -s -o /dev/null -w '%{time_total}s\n' $U   # << 1 s
curl -s $U/healthz                              # ok + RSS
curl -sL "$U/?demo=serpent" | head -1          # MODE DÉMO : prochain serpent…
```
Retour arrière : `ssh astux@ssh-astux.alwaysdata.net 'mv ~/cockpit.prev ~/cockpit'` puis **Redémarrer**.

Configuration du site (déjà faite) : type *Programme utilisateur*, commande `/home/astux/cockpit`,
répertoire `/home/astux`, environnement `GOMEMLIMIT=200MiB`. Le serveur lit `IP` et `PORT` fournis
par alwaysdata. Protocole détaillé et dépannage : voir la doc d'équipe « Protocole de déploiement ».

### Preuve mémoire (Docker, en local)
alwaysdata n'utilise pas Docker : la preuve `--memory=300m` du défi Red Bull se fait en local.
```sh
docker build -t cockpit .
docker run --rm --memory=300m -p 8080:8080 cockpit
curl -s localhost:8080/healthz && docker stats --no-stream
```
Mesures : voir [MEMOIRE.md](MEMOIRE.md).

### Licence et équipe
Code sous licence [MIT](LICENSE) © 2026 équipe Astux : Lillian (serveur), Alexandre (P2P), Meriem et Anaïs (interface), Martin (objets connectés).
Briques libres : Go (BSD-3), Svelte, Vite, Yjs, y-webrtc, y-indexeddb, simple-peer (MIT) ; polices IBM Plex (OFL).

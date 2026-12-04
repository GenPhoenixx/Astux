# Astux
## Projet réalisé lors de la compétition nationale "La Nuit de l'Info"

## Cockpit Explorateur — Nuit de l'Info 2026

Sujet « L'assistance numérique d'un explorateur en conditions extrêmes » + défis
Prends tes ailes !, Débranchez le serveur !, Ctrl+Alt+Lab, curl-moi ça.

### Développement
```sh
cd web && npm install && npm run build   # front -> server/dist (embarqué dans Go)
cd server && go run .                    # http://localhost:8080
cd web && npm run dev                    # (option) hot reload sur :5173, proxy vers :8080
# port 8080 déjà pris : PORT=8099 go run .  puis  API=http://localhost:8099 npm run dev
```

### Démo P2P (Explorateur ↔ QG)
1. Ouvrir le site sur deux appareils (ou deux navigateurs différents), garder le même code mission (`namib` par défaut, ou `?mission=xxx` dans l'URL).
2. Choisir « Explorateur » sur l'un, « QG — Star Command » sur l'autre : chacun affiche « … en direct ● · liaison directe WebRTC ».
3. Les messages passent de navigateur à navigateur. Fermer un côté, écrire de l'autre, rouvrir : le message est rattrapé.

Deux onglets du même navigateur se synchronisent aussi, par BroadcastChannel (« même navigateur »). Détails et limites : [P2P.md](P2P.md).

L'écran de choix du rôle et les vues Explorateur et QG utilisent le style
« Relevé ». Le QG présente des widgets pour les messages, la station, les
balises, les robots et le bracelet. Les mesures sont simulées ; la carte,
les tâches et la check-list partagée ne sont pas encore disponibles dans cette vue.

### Tests
```sh
node tests/twin-parity.mjs     # régénère les valeurs JS du jumeau
cd server && go test ./...     # parité Go/JS (1 000 instants) + pages texte <= 80 col.
```

### Site en ligne
https://astux.alwaysdata.net : HTML pour un navigateur, texte 80 colonnes pour curl.
```sh
curl -sL --max-time 10 https://astux.alwaysdata.net          # cockpit
curl -sL --max-time 10 https://astux.alwaysdata.net/help     # aide et liste des vues
curl -sL --max-time 10 https://astux.alwaysdata.net/robots   # CH2019 et QrX16
curl -sL "https://astux.alwaysdata.net/?demo=serpent"        # mode démo : prochain serpent
curl -s https://astux.alwaysdata.net/healthz                 # état + mémoire (RSS)
```

### Interfaces serveur
- `/signal` : WebSocket de signalisation y-webrtc ; aucune donnée Yjs n'est relayée.
- `/api/snapshot` : `PUT` un objet JSON de check-list (64 Ko maximum), puis `GET` pour le relire. Le snapshot est facultatif, en mémoire et perdu au redémarrage ; `GET` renvoie `404` tant qu'il n'a pas été envoyé.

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

### Licence
Code sous licence [MIT](LICENSE) © 2026 Équipe Astux. Dépendances libres : Go (BSD-3),
Svelte, Vite, Yjs, y-webrtc, y-indexeddb et simple-peer (MIT).

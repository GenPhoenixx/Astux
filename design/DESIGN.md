# Design « Relevé » — Cockpit Namib

> **Thème appliqué (décision du 4 déc.)** : l'appli entière (accueil, cockpit, QG) reprend le thème « clinique » de la maquette QG (`maquettes/qg.html`, classes `.qg.med`) : fond `#E8EFF3`, cartes blanches arrondies (18 px) avec ombre légère, en-têtes de carte pastel (`c-coral` alerte, `c-teal` station, `c-blue` balises, `c-sky` robots, `c-grey` messages / bracelet), bandeau d'alerte corail `#C94B55`, boutons bleus `#3A74AD` arrondis (12 px), tuiles à icône ronde. Il remplace la règle « pas de cartes arrondies lisses » ci-dessous. Variables et classes : `web/src/app.css` (les noms suivent la maquette : `--ground`, `--ink`, `--card`, `.card`, `.chead`, `.tile`, `.row`, `.tag`, `.verdict`, `.alerte`). Le reste de ce document (gestion par exception, ergonomie, accessibilité, budget) s'applique toujours.

Ce document est la référence visuelle et ergonomique du projet. Il complète `ARCHITECTURE.md`, qui reste la référence technique.

- **Maquettes HTML** : `design/maquettes/` (ouvrir `index.html`).
- **Variables CSS** : `design/tokens.css`, à importer tel quel dans le front Svelte.
- **Canevas d'origine** : https://claude.ai/artifact/Lwid6drGgCguz82QCprPdd (ligne A uniquement). Il n'est plus à jour : en cas d'écart, les maquettes du dépôt font foi.

Les maquettes sont **la cible visuelle, pas du code à copier**. Les valeurs affichées (44,1 °C, 34 %…) sont des exemples. En vrai, elles viennent du jumeau numérique (`twin.js`) et des documents Yjs.

## 1. Intention

Un **relevé de terrain**. Fond clair lisible en plein soleil, courbes de niveau en décor, filets noirs, petits libellés en capitales espacées, chiffres en police mono. L'explorateur est fatigué : **l'écran ne montre que ce qui demande une action**. Tout ce qui est normal tient sur une seule ligne.

À garder absolument (décidé avec l'équipe) :
- le décor : courbes de niveau SVG, filets 2 px / 1 px, étiquettes carrées, angles droits ;
- deux polices : IBM Plex Sans Condensed (texte) et IBM Plex Mono (chiffres, heures, coordonnées).

Périmètre (décision du 4 déc.) :
- objets connectés : les **balises GPS** B1 à B6 (position + batterie), une par équipement de sortie, la **station météo Oryx**, les robots **CH2019** / **QrX16** et le **bracelet physio** (le sujet les mentionne ; décision de Martin du 4 déc., les maquettes restent à compléter ; données disponibles : `ch2019(t)`, `qrx16(t)`, `bracelet(t)` dans `twin.js`, voir `docs/objets.md`) ;
- pas de score de vigilance.

À ne pas faire :
- cartes blanches arrondies « lisses » (version rejetée) ;
- dégradés, ombres portées, emoji, vert pour « OK » ;
- bibliothèque de composants UI ou de graphiques.

## 2. Couleurs et sens

| Rôle | Variable | Usage |
|---|---|---|
| Fond | `--ground` #F3F3F0 | Fond de toutes les pages |
| Encre | `--ink` #121212 | Texte, filets de section, cases cochées, bouton principal |
| Encre 2 | `--ink2` #4A4A46 | Texte secondaire, libellés |
| Filet fin | `--hair` #C9C8C2 | Séparateurs de lignes |
| Attention | `--accent` #F25C05 | Bloc plein, toujours avec texte noir. En texte seul : `--accent-text` #A63A00 |
| Danger | `--danger` #C8211B | Plein écran uniquement, texte blanc |
| Info / orage | `--blue` #1F5FCC | Étiquette INFO, orage, hachures de prévision |

- **Mode sombre** (économie de batterie) : classe `.sombre` sur `<html>`. Fond **noir pur** `#000` (sur un écran OLED, un pixel noir est éteint), texte blanc cassé `#E6E4DE`, secondaire `#A3A19A`, filet fin `#34332F`, orange texte `#FF8A3D`, bleu `#7FA6FF`. Le bloc ATTENTION reste orange plein (texte noir), le danger reste rouge plein : ils sont rares, la visibilité passe avant la batterie. Contrastes sur noir : 16,5:1, 8,1:1, 9:1 et 8,8:1.
  - Activation automatique du coucher au lever du soleil et sous 30 % de batterie (`navigator.getBattery()` quand il existe), bouton pour forcer dans un sens ou dans l'autre, `prefers-color-scheme: dark` respecté au premier lancement.
  - Le jour, le fond clair reste le défaut : il est plus lisible en plein soleil.
  - Rouge sur noir abandonné (rejeté par l'équipe le 4 déc.).
- **La couleur n'est jamais seule** : toujours un mot (`ATT.`, `BLOQUANT`) ou une forme (case, point).

## 3. Typographie

| Élément | Police | Taille / graisse |
|---|---|---|
| Valeur héros (air, sol) | Mono | 34–60 px / 600 |
| Titre d'alerte (« Élevé », « Pas prêt ») | Condensed | 44–46 px / 700 |
| Titre de page | Condensed | 32 px / 700 |
| Élément de liste | Condensed | 18–19 px / 600 |
| Texte courant, consignes | Condensed | 17–18 px / 400–500 |
| Détail, horodatage, coordonnées | Mono | 13 px / 400 |
| Libellé de section (`.lbl`) | Condensed | 12 px / 600, capitales, espacement .12em |

Chiffres toujours en `font-variant-numeric: tabular-nums`, pour qu'ils ne « sautent » pas à chaque seconde.

## 4. Composants

Chacun correspond à un composant Svelte. Ils sont tous visibles dans les maquettes.

- **EnTete** : libellé de section, titre, ligne mono (heure · lieu · « QG en direct ● »). Bouton SOS carré 64 px à droite (appui long 2 s). Courbes de niveau SVG en fond, en `position:absolute`.
- **BlocAlerte** : fond `--accent`, padding 14/16, libellé en capitales + étiquette mono encadrée (`ATTENTION`, `BALISES · 14:42`), titre 44–46 px, consigne 18 px. Un seul par écran.
- **Mesures** : grille de 2 à 4 cellules, filet 2 px en haut, filets fins entre cellules. Contenu : libellé, valeur mono, sous-texte.
- **Section** : en-tête `.sec` (libellé à gauche, compteur mono à droite, filet 2 px dessous), puis des lignes.
- **Ligne** : hauteur ≥ 52 px, filet fin dessous. Pastille à gauche, texte principal + détail mono, action ou statut à droite. Pastilles possibles :
  - `ATT.` : carré orange plein ;
  - `INFO` : contour bleu ;
  - `!` : carré orange (bloquant) ;
  - case cochée : carré noir avec coche blanche.
- **BoutonPrincipal** : bloc noir plein, 52–56 px, texte 17 px gras, flèche mono `→`. Une seule action principale par écran. Désactivé : pointillés gris.
- **BoutonSecondaire** : contour noir 2 px, 44 px (« Voir sur la carte », « Acquitter »).
- **Courbe** : SVG dessiné à la main.
  - passé en trait plein, prévision en pointillés ;
  - point orange pour « maintenant » ;
  - zone d'orage hachurée en bleu ;
  - ligne de seuil en pointillés.
- **BarreOnglets** : 4 onglets (Cockpit, Sortie, Tâches, Carte). La météo détaillée est dans le widget Station du cockpit, filet 2 px au-dessus. L'onglet actif est marqué d'un trait de 4 px en haut (`box-shadow: inset 0 4px 0`).
- **AlerteDanger** : overlay plein écran `--danger`, pictogramme blanc, titre 56 px, consigne 22 px, « Envoyée au QG à hh:mm:ss ». Bouton blanc 76 px « Maintenir pour acquitter ». Son et vibration longue.
- **Barre texte** `[######--]` en mono : même motif que la version curl.
- **Widget** (composant central du cockpit et du QG, `Widget.svelte`) : un widget par source (station Oryx, balises GPS, sortie, messages).
  - **Replié** : toute la ligne est cliquable (≥ 64 px, `<button aria-expanded>`), filet 2 px au-dessus. À gauche : libellé `.lbl` + étiquette `ATT.` (18 px de haut) s'il y a un problème, puis une ligne de résumé 18 px. À droite : la valeur clé en mono 24 px (orange texte si attention), puis un carré 32 px `+` / `−` (noir plein quand ouvert).
  - **Déplié** : les stats complètes sous un filet fin (courbe, mesures, liste, carte, action). Contenu monté avec `{#if ouvert}` : il n'existe en mémoire que lorsqu'il est ouvert.
  - **Un seul widget ouvert à la fois** par écran. L'état ouvert/fermé est local (jamais partagé en P2P).
  - **Au QG**, un widget replié garde un aperçu (2 à 4 chiffres ou le dernier message), et le widget ouvert prend toute la ligne : `grid-column: 1 / -1` avec `grid-auto-flow: dense` sur la grille.
  - Un problème doit se voir **sans ouvrir** : étiquette `ATT.` + valeur en orange.

Icônes : SVG en ligne, trait 2 px, `stroke="currentColor"`, 24 px. Pas de fichier image.

## 5. Écrans

| Maquette | Rôle | Contenu, dans l'ordre |
|---|---|---|
| `planche.html` | Explorateur | Le cockpit dans 3 états côte à côte : tout replié, Station ouverte, Balises ouvertes |
| `cockpit.html` | Explorateur | En-tête + SOS → BlocAlerte → 4 widgets : Station Oryx (déplié : air + min/max, courbe 24 h, sol/humidité/vent/pression, « calculé sur ce téléphone »), Balises GPS (déplié : carte du camp, balises en attention, le reste sur une ligne, « Ouvrir la carte »), Sortie (déplié : verdict, à régler, BoutonPrincipal), Messages QG (déplié : 3 derniers, champ d'envoi) → Onglets. URL : `?ouvert=st|ba|so|me`, `?sombre`, `?danger` |
| `sortie.html` | Explorateur | En-tête sortie → BlocAlerte verdict (« Pas prêt », barre 4/6) → Section « À régler » (balise trop faible, objet loin du sac) → Section « Prêts » (regroupés) → ligne P2P → BoutonPrincipal (désactivé tant que pas prêt) |
| `carte.html` | Explorateur | En-tête position → bascule d'échelle Camp / Sortie → carte SVG (toi, balises, tente, itinéraire, distance à la balise éloignée) → Section « Balises GPS » (les anomalies d'abord, le reste sur une ligne) → Onglets |
| `qg.html` | QG (Star Command) | En-tête → grille de widgets : À traiter (jamais replié), Balises GPS (ouvert dans la maquette : carte + tableau des 6 balises avec batterie, autonomie, position), Station Oryx, Sortie, Messages → pied de page P2P |
| `systeme.html` | Référence | Couleurs, typo, niveaux d'alerte, ergonomie, responsive, apport par défi |

États à prévoir : `?sombre` et `?danger` dans l'URL des maquettes montrent ces états (cockpit). Dans l'appli, ce sont une classe `.sombre` et un store d'alerte.

**Règle d'affichage du cockpit (gestion par exception)** :
1. S'il y a une alerte DANGER, l'overlay plein écran passe par-dessus tout.
2. Sinon, la pire alerte ATTENTION remplit le BlocAlerte. S'il n'y en a aucune, le bloc devient une ligne neutre « Conditions normales ».
3. Les widgets, toujours dans le même ordre (Station, Balises, Sortie, Messages), repliés par défaut. Un widget en défaut affiche `ATT.` et sa valeur en orange sans être ouvert.
4. Ouvrir un widget ferme le précédent. L'alerte du haut ne se replie jamais.

## 6. Niveaux d'alerte

| Niveau | Téléphone | QG | curl |
|---|---|---|---|
| Info | Ligne dans le widget concerné, pas de vibration | Ligne grisée | `[INFO]` |
| Attention | BlocAlerte, vibration courte | Ligne + « Acquitter » | `[ATTENTION]` |
| Danger | Plein écran, son, vibration longue, envoi immédiat au QG, acquittement par appui long 2 s | En tête, plein contraste | `[DANGER]` |

Un acquittement, d'un côté ou de l'autre, se propage en P2P (Yjs).

## 7. Responsive

- **Téléphone** (< 600 px) : 1 colonne, marge 16 px, barre d'onglets en bas. Les maquettes sont dessinées en 390 × 844 : en vrai, largeur fluide jusqu'à 480 px, centrée au-delà.
- **Tablette** (600–1024 px) : 2 colonnes.
- **QG** (> 1024 px) : 3 colonnes ; le widget ouvert prend toute la ligne.
- Une seule règle de grille, sans media query par écran : `repeat(auto-fit, minmax(min(360px, 100%), 1fr))` (classe `.grid-cartes`).
- Zones tactiles ≥ 44 px, 64 px pour SOS et danger. Texte courant ≥ 17 px.

## 8. Contraintes par défi

- **Sujet national** : lisible en plein soleil, gestion par exception, SOS toujours visible, mode sombre.
- **Prends tes ailes ! (mémoire < 300 Mo)** :
  - Polices auto-hébergées en woff2, sous-ensemble latin, 5 fichiers au maximum (voir `tokens.css`). Pas de Google Fonts en production.
  - Courbes de niveau, icônes et graphiques en SVG en ligne. Aucune image bitmap, aucune bibliothèque UI ou de graphiques.
  - Une seule horloge globale pour rafraîchir les valeurs. Les courbes recalculent leurs points, sans historique stocké.
  - Widgets : le contenu déplié est monté avec `{#if}` et détruit à la fermeture ; un seul ouvert à la fois.
- **Débranchez le serveur ! (P2P)** :
  - « QG en direct ● » dans l'en-tête, avec l'état réel de la connexion WebRTC.
  - Chaque coche et chaque acquittement affiche son origine (« cochée par le QG à 14:38 »).
  - Messages sans serveur.
- **Ctrl+Alt+Lab (jumeau)** :
  - Chaque mesure nomme son objet (station Oryx, balise B1 à B6).
  - Étiquette « BALISES · hh:mm » sur le verdict, bouton « Voir sur la carte » sur un objet loin du sac.
  - Balise en attention si batterie < 30 % (ou insuffisante pour la durée de la sortie) ou à plus de 10 m du sac.
  - Mention « calculé sur ce téléphone ».
  - Un widget par objet connecté : le déplier montre son jumeau en temps réel.
- **curl-moi ça** : la version texte correspond à tous les widgets dépliés : même ordre de sections et les mêmes libellés en capitales. Elle utilise des filets `===`/`---`, les barres `[####--]` et les mêmes niveaux `[INFO]`/`[ATTENTION]`/`[DANGER]`, sur 80 colonnes maximum. La couleur ANSI de l'attention est l'orange, seulement avec `?color=1`.

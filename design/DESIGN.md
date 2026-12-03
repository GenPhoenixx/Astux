# Design « Relevé » — Cockpit Namib

Ce document est la référence visuelle et ergonomique du projet. Il complète `ARCHITECTURE.md`, qui reste la référence technique.

- **Maquettes HTML** : `design/maquettes/` (ouvrir `index.html`).
- **Variables CSS** : `design/tokens.css`, à importer tel quel dans le front Svelte.
- **Canevas d'origine** : https://claude.ai/artifact/Lwid6drGgCguz82QCprPdd (ligne A uniquement).

Les maquettes sont **la cible visuelle, pas du code à copier**. Les valeurs affichées (44,1 °C, 34 %…) sont des exemples. En vrai, elles viennent du jumeau numérique (`twin.js`) et des documents Yjs.

## 1. Intention

Un **relevé de terrain**. Fond clair lisible en plein soleil, courbes de niveau en décor, filets noirs, petits libellés en capitales espacées, chiffres en police mono. L'explorateur est fatigué : **l'écran ne montre que ce qui demande une action**. Tout ce qui est normal tient sur une seule ligne.

À garder absolument (décidé avec l'équipe) :
- le décor : courbes de niveau SVG, filets 2 px / 1 px, étiquettes carrées, angles droits ;
- deux polices : IBM Plex Sans Condensed (texte) et IBM Plex Mono (chiffres, heures, coordonnées).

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

- **Mode nuit** : classe `.nuit` sur `<html>` (rouge sur noir). Il s'active au coucher du soleil, avec un bouton pour forcer.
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
- **BlocAlerte** : fond `--accent`, padding 14/16, libellé en capitales + étiquette mono encadrée (`ATTENTION`, `TAG-Q · 14:42`), titre 44–46 px, consigne 18 px. Un seul par écran.
- **Mesures** : grille de 2 à 4 cellules, filet 2 px en haut, filets fins entre cellules. Contenu : libellé, valeur mono, sous-texte.
- **Section** : en-tête `.sec` (libellé à gauche, compteur mono à droite, filet 2 px dessous), puis des lignes.
- **Ligne** : hauteur ≥ 52 px, filet fin dessous. Pastille à gauche, texte principal + détail mono, action ou statut à droite. Pastilles possibles :
  - `ATT.` : carré orange plein ;
  - `INFO` : contour bleu ;
  - `!` : carré orange (bloquant) ;
  - case cochée : carré noir avec coche blanche.
- **BoutonPrincipal** : bloc noir plein, 52–56 px, texte 17 px gras, flèche mono `→`. Une seule action principale par écran. Désactivé : pointillés gris.
- **BoutonSecondaire** : contour noir 2 px, 44 px (« Faire sonner », « Acquitter »).
- **Courbe** : SVG dessiné à la main.
  - passé en trait plein, prévision en pointillés ;
  - point orange pour « maintenant » ;
  - zone d'orage hachurée en bleu ;
  - ligne de seuil en pointillés.
- **BarreOnglets** : 5 onglets (Cockpit, Météo, Sortie, Tâches, Carte), filet 2 px au-dessus. L'onglet actif est marqué d'un trait de 4 px en haut (`box-shadow: inset 0 4px 0`).
- **AlerteDanger** : overlay plein écran `--danger`, pictogramme blanc, titre 56 px, consigne 22 px, « Envoyée au QG à hh:mm:ss ». Bouton blanc 76 px « Maintenir pour acquitter ». Son et vibration longue.
- **Barre texte** `[######--]` en mono : même motif que la version curl.

Icônes : SVG en ligne, trait 2 px, `stroke="currentColor"`, 24 px. Pas de fichier image.

## 5. Écrans

| Maquette | Rôle | Contenu, dans l'ordre |
|---|---|---|
| `cockpit.html` | Explorateur | En-tête + SOS → BlocAlerte chaleur → Mesures air/sol → Section « À faire » (1 ligne + BoutonPrincipal) → Section « Ensuite » (orage + « Tout le reste va bien ») → Onglets |
| `meteo.html` | Explorateur | En-tête station Oryx → air en grand + min/max → Courbe 24 h → Mesures sol/humidité/vent/pression → mention « calculé sur ce téléphone » |
| `sortie.html` | Explorateur | En-tête sortie → BlocAlerte verdict (« Pas prêt », barre 6/8) → Section « À régler » → Section « Prêts » (regroupés) → ligne P2P → BoutonPrincipal (désactivé tant que pas prêt) |
| `qg.html` | QG (Star Command) | En-tête → 4 mesures vitales (air en orange) → grille : À traiter, Sortie, Messages, Position, Vigilance, Objets connectés → pied de page P2P |
| `systeme.html` | Référence | Couleurs, typo, niveaux d'alerte, ergonomie, responsive, apport par défi |

États à prévoir : `?nuit` et `?danger` dans l'URL des maquettes montrent ces états (cockpit). Dans l'appli, ce sont une classe `.nuit` et un store d'alerte.

**Règle d'affichage du cockpit (gestion par exception)** :
1. S'il y a une alerte DANGER, l'overlay plein écran passe par-dessus tout.
2. Sinon, la pire alerte ATTENTION remplit le BlocAlerte. S'il n'y en a aucune, le bloc devient une ligne neutre « Conditions normales ».
3. « À faire » : la prochaine action bloquante (sortie, tâche en retard), une seule.
4. « Ensuite » : les infos, puis une ligne de synthèse si robots, matériel et vigilance sont OK. Sinon, une ligne par élément en défaut.

## 6. Niveaux d'alerte

| Niveau | Téléphone | QG | curl |
|---|---|---|---|
| Info | Ligne dans « Ensuite », pas de vibration | Ligne grisée | `[INFO]` |
| Attention | BlocAlerte, vibration courte | Ligne + « Acquitter » | `[ATTENTION]` |
| Danger | Plein écran, son, vibration longue, envoi immédiat au QG, acquittement par appui long 2 s | En tête, plein contraste | `[DANGER]` |

Un acquittement, d'un côté ou de l'autre, se propage en P2P (Yjs).

## 7. Responsive

- **Téléphone** (< 600 px) : 1 colonne, marge 16 px, barre d'onglets en bas. Les maquettes sont dessinées en 390 × 844 : en vrai, largeur fluide jusqu'à 480 px, centrée au-delà.
- **Tablette** (600–1024 px) : 2 colonnes.
- **QG** (> 1024 px) : 3 colonnes.
- Une seule règle de grille, sans media query par écran : `repeat(auto-fit, minmax(min(360px, 100%), 1fr))` (classe `.grid-cartes`).
- Zones tactiles ≥ 44 px, 64 px pour SOS et danger. Texte courant ≥ 17 px.

## 8. Contraintes par défi

- **Sujet national** : lisible en plein soleil, gestion par exception, SOS toujours visible, mode nuit.
- **Prends tes ailes ! (mémoire < 300 Mo)** :
  - Polices auto-hébergées en woff2, sous-ensemble latin, 5 fichiers au maximum (voir `tokens.css`). Pas de Google Fonts en production.
  - Courbes de niveau, icônes et graphiques en SVG en ligne. Aucune image bitmap, aucune bibliothèque UI ou de graphiques.
  - Une seule horloge globale pour rafraîchir les valeurs. Les courbes recalculent leurs points, sans historique stocké.
- **Débranchez le serveur ! (P2P)** :
  - « QG en direct ● » dans l'en-tête, avec l'état réel de la connexion WebRTC.
  - Chaque coche et chaque acquittement affiche son origine (« cochée par le QG à 14:38 »).
  - Messages sans serveur.
- **Ctrl+Alt+Lab (jumeau)** :
  - Chaque mesure nomme son objet (station Oryx, balise Tag-Q, CH2019, QrX16, bracelet).
  - Étiquette « TAG-Q · hh:mm » sur le verdict, bouton « Faire sonner » sur une balise absente.
  - Mention « calculé sur ce téléphone ».
- **curl-moi ça** : la version texte reprend le même ordre de sections et les mêmes libellés en capitales. Elle utilise des filets `===`/`---`, les barres `[####--]` et les mêmes niveaux `[INFO]`/`[ATTENTION]`/`[DANGER]`, sur 80 colonnes maximum. La couleur ANSI de l'attention est l'orange, seulement avec `?color=1`.

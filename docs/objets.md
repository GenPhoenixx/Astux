# Fiches des objets connectés — défi Ctrl+Alt+Lab (EPSI)

Le défi demande d'imaginer des objets connectés utiles à l'explorateur et de les intégrer au site sous forme de **jumeau numérique** : des mesures réalistes simulées, visualisées en temps réel, sans matériel.

**Principe commun aux cinq objets.** Chaque mesure est une fonction pure du temps : `mesure(t)`, où `t` est en secondes Unix. Le même code existe deux fois, en JavaScript (`web/src/lib/twin.js`, exécuté sur le téléphone) et en Go (`server/twin/`, exécuté par le serveur pour curl). À la même seconde, le navigateur et `curl` affichent donc exactement les mêmes valeurs, sans échanger ni stocker aucune donnée. Le bruit vient d'un hash entier déterministe, interpolé pour éviter les sauts. Un test compare les deux versions champ par champ sur 1 548 instants : `node tests/twin-parity.mjs && (cd server && go test ./...)`.

**Mode démo.** Ajouter `?demo=orage`, `sable`, `serpent` ou `malaise` à l'URL, dans le navigateur ou dans curl, avance l'horloge jusqu'à une minute après le début du prochain événement de ce type. Le calcul part de l'heure réelle, si bien que le téléphone et curl tombent au même instant et affichent les mêmes alertes.

**Simuler un dépassement.** Le bouton « Simuler un dépassement » du site (cockpit et QG), ou `curl -d evenement=serpent <site>/demo` dans un terminal, fait la même chose **pour tous les écrans** pendant 8 min : l'alerte correspondante (serpent, malaise, orage, vent de sable) s'affiche immédiatement sur l'écran qui l'a lancée, et en moins de 10 s sur les autres. « Temps réel » (ou `evenement=stop`) arrête la simulation.

| Objet | Fonction JS / Go | Vue navigateur | Vue curl |
|---|---|---|---|
| Balises GPS B1 à B6 | `balises(t)` / `Balises(t)` | Cockpit (Balises GPS) | `/sortie`, `/` |
| Station météo Oryx | `station(t)` / `Station(t)` | Cockpit (Station Oryx) | `/meteo`, `/` |
| Robot sentinelle CH2019 | `ch2019(t)` / `CH2019(t)` | Cockpit (Robots) | `/robots`, `/` |
| Mule QrX16 | `qrx16(t)` / `QrX16(t)` | Cockpit (Robots) | `/robots`, `/` |
| Bracelet physio | `bracelet(t)` / `Bracelet(t)` | Cockpit (Explorateur) | `/sante`, `/` |

---

## 1. Balises GPS B1 à B6 (objet principal)

**Besoin.** Avant chaque sortie, le sujet demande de vérifier « le plus automatiquement possible » que le matériel est présent et que ses batteries tiendront la sortie. L'explorateur est fatigué et peut oublier une gourde ou partir avec un téléphone satellite vide.

**Objet.** Une petite balise GPS collée sur chaque équipement de sortie : sac à dos (B1), trousse (B2), deux gourdes (B3, B4), téléphone satellite (B5) et lampe (B6).

**Mesures.**
- Position GPS (latitude, longitude), et distance au sac en mètres.
- Batterie en %, et autonomie restante en minutes.

**Modèle simulé.**
- Avec l'explorateur, la position flotte de ±2 m autour du sac.
- Toutes les 30 min, chaque objet sauf le sac a 8 % de chances d'avoir été oublié à la tente, aux panneaux ou à l'abri, entre 30 et 55 m du sac.
- La batterie perd 9 points par heure, soit 11 h d'autonomie, et est rechargée selon un cycle de 5 à 10 h propre à chaque balise.

**Règles.** Une balise passe « en attention » à plus de 10 m du sac ou sous 30 % de batterie. Le verdict de sortie est « prêt » quand les 6 balises sont prêtes.

## 2. Station météo Oryx (camp)

**Besoin.** Au sol, la température peut atteindre 70 °C. Il faut anticiper le coup de chaleur, les orages et les vents de sable.

**Mesures.**
- Air et sol (°C), hygrométrie (%).
- Vent, rafales (km/h) et direction.
- Pression (hPa) et sa tendance sur 3 h.
- Minimum et maximum de l'air dans la journée.

**Modèle simulé.**
- Cycle jour/nuit : l'air varie d'environ 20 °C à 3 h à 45 °C vers 15 h, le sol de 17 à 69 °C. L'humidité varie à l'inverse.
- Orage : un jour sur 2,5 environ, entre 18 h et 21 h, pendant 2 h.
- Vent de sable : 15 % de chances par fenêtre de 4 h, pendant 40 min, avec un vent de 45 à 65 km/h. La pression baisse de 4 hPa dans l'heure qui précède, comme le ferait un vrai signe avant-coureur.

**Alertes.**
- Danger : orage ou vent de sable en cours, ou qui commence dans les 30 min.
- Information : orage dans les 6 h, ou vent de sable prévu.
- Attention : chaleur élevée (risque modéré dès 35 °C, élevé dès 41 °C).

## 3. Robot sentinelle CH2019

**Besoin.** Le sujet décrit un robot qui tourne autour du camp et détecte, par exemple, les serpents.

**Mesures.**
- Position GPS et côté de la ronde (nord, est, sud, ouest).
- Numéro du tour.
- Batterie, et temps restant avant la fin de la ronde ou la reprise.
- Détection de serpent : côté et distance au camp.

**Modèle simulé.**
- Ronde sur un carré de 100 m de côté centré sur le camp, à 0,5 m/s : un tour en 13 min 20 s.
- 3 h de ronde (−25 points de batterie par heure), puis 1 h de recharge à la borne des panneaux solaires (+75 points par heure).
- Les positions sont calculées en lignes droites, sans trigonométrie, pour que Go et JS donnent exactement le même résultat.
- Serpent : 5 % de chances par fenêtre de 30 min. Le serpent n'est détecté que si le robot est en ronde. Il est signalé à l'endroit où se trouve le robot, pendant 10 min.

**Alertes.**
- Danger : serpent détecté (« côté ouest, à 64 m du camp »).
- Information : CH2019 en recharge, donc surveillance interrompue jusqu'à l'heure de reprise.

## 4. Mule QrX16

**Besoin.** Le sujet décrit une mule 4x4 qui peut ramener l'explorateur au camp ou à une hélisurface. Elle sert aussi au ravitaillement.

**Mesures.**
- Position GPS et distance au camp.
- État : camp, aller, site ou retour.
- Batterie (%) et charge transportée (kg).
- Heure d'arrivée prévue au camp.

**Modèle simulé.**
- Deux départs possibles par jour, à 6 h et à 17 h, avec 70 % de chances chacun.
- Destination : le puits (eau, à 2,5 km) ou l'hélisurface (ravitaillement, à 3 km).
- Une mission dure 2 h 30 : 45 min d'aller en ligne droite, 1 h de chargement de 40 à 80 kg, puis 45 min de retour.
- La consommation dépend de la charge : de 14 à 18 points par heure. Au camp, la mule se recharge de 20 points par heure.

**Alerte.** Information : QrX16 en mission, avec l'heure de retour au camp.

## 5. Bracelet physio (explorateur)

**Besoin.** Le sujet demande de surveiller « quelques paramètres physiologiques » de l'explorateur, dont la vigilance baisse avec la fatigue, et de prévenir le QG.

**Mesures.**
- Fréquence cardiaque (bpm) et température cutanée (°C).
- Activité prévue.
- Risque physiologique : faible, modéré ou élevé.
- Batterie.

**Modèle simulé.**
- Le planning de la journée fixe l'activité : sommeil de 22 h à 5 h, marche de 6 h à 10 h, travail au camp de 10 h à 12 h et de 16 h à 19 h, repos à l'ombre aux heures chaudes.
- La fréquence cardiaque dépend de l'activité (52 à 105 bpm) et augmente avec la chaleur de l'air mesurée par la station Oryx.
- Malaise (coup de chaleur) : 12 % de chances par jour, entre 13 h et 16 h, pendant 20 min, avec environ 140 bpm et une peau à 38,6 °C.
- La batterie perd 3 points par heure. Elle est rechargée chaque soir à 21 h.

**Règles.**
- Risque modéré dès 115 bpm ou une peau à 37 °C.
- Risque élevé dès 130 bpm ou 38 °C.

**Alertes.**
- Danger : malaise suspecté (ombre, eau, prévenir le QG).
- Attention : effort sous chaleur, ou bracelet à recharger (sous 30 %).

---

## Limites assumées

- Les objets n'existent pas : le jumeau produit des mesures plausibles, mais aucun modèle physique précis n'est derrière.
- Les événements sont tirés au hasard par un hash, donc ils sont reproductibles. Le même instant donne toujours le même orage ou le même serpent, ce qui permet la démo et le test de parité.
- Les objets ne s'influencent que dans un sens. Le bracelet lit la température de l'air de la station. En revanche, un vent de sable ne fait pas rentrer la mule plus tôt.

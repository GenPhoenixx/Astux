// Jumeau numérique côté client. Même logique, à l'identique, dans server/twin/twin.go.
// Règle de parité : uniquement des entiers 32 bits pour le hash (Math.imul, >>> 0),
// valeurs arrondies à 0,1. Toute modification ici doit être reportée en Go, puis
// `node tests/twin-parity.mjs && go test ./twin/` (depuis server/) doit passer.

const SEED = 2026;

// Hash entier déterministe -> [0, 1).
// NB : le `>>> 0` final manque dans l'exemple d'ARCHITECTURE.md ; sans lui, le
// résultat est signé et tombe dans [-0.5, 0.5).
function hash(a, b, c) {
  let h = Math.imul(a ^ 0x9e3779b9, 0x85ebca6b) >>> 0;
  h = Math.imul(h ^ b, 0xc2b2ae35) >>> 0;
  h = Math.imul(h ^ c, 0x27d4eb2f) >>> 0;
  return ((h ^ (h >>> 15)) >>> 0) / 4294967296;
}

// Bruit lissé dans [-0.5, 0.5), interpolé entre fenêtres de 10 s.
function noise(sensorId, t) {
  const k = Math.floor(t / 10), f = t / 10 - k;
  const a = hash(SEED, sensorId, k), b = hash(SEED, sensorId, k + 1);
  return a + (b - a) * f - 0.5;
}

// Bruit lent dans [-0.5, 0.5), interpolé entre fenêtres de w secondes.
function slow(sensorId, t, w) {
  const k = Math.floor(t / w), f = t / w - k;
  const a = hash(SEED, sensorId, k), b = hash(SEED, sensorId, k + 1);
  return a + (b - a) * f - 0.5;
}

// Capteurs (identifiants partagés avec twin.go).
export const SENSOR_AIR = 1;
const SENSOR_SOL = 2, SENSOR_HUM = 3, SENSOR_VENT = 4, SENSOR_RAFALE = 5,
  SENSOR_DIR = 6, SENSOR_PRESS = 7;
const EV_ORAGE = 900, EV_SABLE = 910;

// Cycle jour/nuit dans [-1, 1] : -1 vers 3 h, +1 vers 15 h (heure de Namibie).
function dayCycle(t) {
  const h = ((t / 3600 + 2) % 24 + 24) % 24; // heure de Namibie (UTC+2)
  return Math.sin((2 * Math.PI * (h - 9)) / 24);
}

// Température de l'air (°C) au camp, station Oryx. t en secondes Unix (entier).
export function airTemp(t) {
  const day = dayCycle(t);
  return Math.round((32.5 + 12.5 * day + 2 * noise(SENSOR_AIR, t)) * 10) / 10;
}

// ---------------------------------------------------------------------------
// Station météo Oryx (camp) : air, sol, hygrométrie, vent, pression, et deux
// événements prévus à l'avance (orage, vent de sable). Tout dépend de t.

export const DIRECTIONS = ['N', 'NE', 'E', 'SE', 'S', 'SO', 'O', 'NO'];
// Risque de coup de chaleur d'après l'air (l'air est très sec : pas de
// correction d'humidité). 0 faible, 1 modéré, 2 élevé (attention).
export const CHALEUR = ['faible', 'modéré', 'élevé'];
const CHALEUR_MODERE = 35, CHALEUR_ELEVE = 41;

const ORAGE_PROBA = 0.4; // un jour sur 2,5 environ
const ORAGE_DUREE = 2 * 3600;
const SABLE_FENETRE = 4 * 3600;
const SABLE_PROBA = 0.15; // par fenêtre de 4 h
const SABLE_DUREE = 40 * 60;

// Début du jour (minuit, heure de Namibie) contenant t, en secondes Unix.
function dayStart(t) {
  return Math.floor((t + 7200) / 86400) * 86400 - 7200;
}

// Prochain orage qui n'est pas terminé à t : {start, end}, ou {0, 0} si aucun
// aujourd'hui ni demain. Début entre 18 h et 21 h, durée 2 h.
export function orage(t) {
  const d0 = Math.floor((t + 7200) / 86400);
  for (let d = d0; d <= d0 + 1; d++) {
    if (hash(SEED, EV_ORAGE, d) >= ORAGE_PROBA) continue;
    const start = d * 86400 - 7200 + (18 + Math.floor(hash(SEED, EV_ORAGE + 1, d) * 4)) * 3600;
    if (start + ORAGE_DUREE > t) return { start, end: start + ORAGE_DUREE };
  }
  return { start: 0, end: 0 };
}

// Prochain vent de sable qui n'est pas terminé à t (fenêtres de 4 h, dans les
// 12 h à venir) : {start, end}, ou {0, 0}. Durée 40 min.
export function sable(t) {
  const k0 = Math.floor(t / SABLE_FENETRE);
  for (let k = k0; k <= k0 + 3; k++) {
    if (hash(SEED, EV_SABLE, k) >= SABLE_PROBA) continue;
    const start = k * SABLE_FENETRE + Math.floor(hash(SEED, EV_SABLE + 1, k) * 12) * 600;
    if (start + SABLE_DUREE > t) return { start, end: start + SABLE_DUREE };
  }
  return { start: 0, end: 0 };
}

// Pression (hPa, entier) : baisse de 4 hPa dans l'heure qui précède un vent de sable.
function pressure(t) {
  const ev = sable(t);
  let drop = 0;
  if (ev.start > 0 && t < ev.end) drop = Math.min(Math.max((t - (ev.start - 3600)) / 3600, 0), 1) * 4;
  return Math.round(1009 - 2 * dayCycle(t) + 3 * slow(SENSOR_PRESS, t, 3600) - drop);
}

// Min et max de l'air sur la journée (pas de 10 min), avec leur heure.
export function airDay(t) {
  const d = dayStart(t);
  let min = Infinity, max = -Infinity, minAt = d, maxAt = d;
  for (let i = 0; i < 144; i++) {
    const s = d + i * 600, v = airTemp(s);
    if (v < min) { min = v; minAt = s; }
    if (v > max) { max = v; maxAt = s; }
  }
  return { min, minAt, max, maxAt };
}

// Toutes les mesures de la station à l'instant t.
export function station(t) {
  const day = dayCycle(t);
  const air = airTemp(t);
  const ev = sable(t);
  const inSable = ev.start > 0 && t >= ev.start && t < ev.end;
  let wind = Math.round(14 + 8 * day + 10 * noise(SENSOR_VENT, t));
  if (inSable) wind = Math.round(55 + 10 * noise(SENSOR_VENT, t));
  const gust = Math.max(wind, Math.round(wind * 1.5 + 6 * noise(SENSOR_RAFALE, t)));
  const press = pressure(t);
  return {
    air,
    sol: Math.round((43 + 25 * day + 3 * noise(SENSOR_SOL, t)) * 10) / 10,
    hum: Math.round(15 - 9 * day + 4 * noise(SENSOR_HUM, t)),
    wind,
    gust,
    dir: DIRECTIONS[Math.floor(hash(SEED, SENSOR_DIR, Math.floor(t / 3600)) * 8)],
    press,
    trend: press - pressure(t - 3 * 3600), // hPa en 3 h
    heat: air >= CHALEUR_ELEVE ? 2 : air >= CHALEUR_MODERE ? 1 : 0,
    ...airDay(t),
    orage: orage(t),
    sable: ev,
  };
}

// ---------------------------------------------------------------------------
// Balises GPS B1 à B6 : une balise posée sur chaque équipement de sortie.
// Chaque balise remonte sa position GPS (d'où sa distance au sac) et sa
// batterie. Tout est calculé à partir de t : rien n'est stocké ni échangé.
// Spécification : ARCHITECTURE.md §6 et design/DESIGN.md.

// Position du sac (B1, avec l'explorateur, au camp), en degrés décimaux.
export const CAMP = { lat: -24.73412, lon: 15.29285 };
const M_PER_DEG_LAT = 111320; // mètres par degré de latitude
const M_PER_DEG_LON = 101120; // mètres par degré de longitude à -24,7° (cos fixé : pas de trigo à comparer)

// Au-delà de 10 m du sac, l'objet est « loin du sac » (attention).
export const BALISE_MAX_M = 10;
// Sous 30 % de batterie, la balise est « à recharger » (attention).
export const BALISE_MIN_BATTERY = 30;
// Une balise perd 9 points de batterie par heure : 100 % tiennent 11 h.
export const BALISE_DRAIN_H = 9;

// Fenêtre d'oubli : toutes les 30 min, chaque objet (sauf le sac lui-même) a
// une chance d'avoir été laissé ailleurs dans le camp. Scénario déterministe.
const OUBLI_FENETRE = 1800;
const OUBLI_PROBA = 0.08;

// Endroits du camp où un objet peut être oublié (décalage en mètres, est/nord).
export const LIEUX = [
  { name: 'tente', dx: 28, dy: -19 },
  { name: 'panneaux', dx: -45, dy: 22 },
  { name: 'abri', dx: 15, dy: 52 },
];

// period : durée entre deux recharges (s) ; phase : décalage du cycle.
export const BALISES = [
  { num: 1, name: 'Sac à dos', period: 10 * 3600, phase: 7 * 3600, fixe: true },
  { num: 2, name: 'Trousse', period: 6 * 3600, phase: 1 * 3600 },
  { num: 3, name: 'Gourde 1', period: 7 * 3600, phase: 4 * 3600 },
  { num: 4, name: 'Gourde 2', period: 7.5 * 3600, phase: 2 * 3600 },
  { num: 5, name: 'Tél. satellite', period: 5 * 3600, phase: 3 * 3600 },
  { num: 6, name: 'Lampe', period: 8 * 3600, phase: 6 * 3600 },
];

const round1 = (x) => Math.round(x * 10) / 10;
const round5 = (x) => Math.round(x * 1e5) / 1e5;

// État d'une balise à l'instant t (secondes Unix, entier).
export function balise(def, t) {
  const w = Math.floor(t / OUBLI_FENETRE);
  const oubli = !def.fixe && hash(SEED, 100 + def.num, w) < OUBLI_PROBA;
  let dx = round1(noise(300 + def.num, t) * 4); // flottement GPS : ±2 m
  let dy = round1(noise(400 + def.num, t) * 4);
  let where = '';
  if (oubli) {
    const l = LIEUX[Math.floor(hash(SEED, 150 + def.num, w) * LIEUX.length)];
    dx = round1(l.dx + dx);
    dy = round1(l.dy + dy);
    where = l.name;
  }
  const dist = round1(Math.sqrt(dx * dx + dy * dy));
  const near = dist <= BALISE_MAX_M;
  // Décharge linéaire, recharge complète au début de chaque cycle (entiers).
  const m = (((t + def.phase) % def.period) + def.period) % def.period;
  const battery = 100 - Math.floor((BALISE_DRAIN_H * m) / 3600);
  return {
    id: 'B' + def.num,
    name: def.name,
    lat: round5(CAMP.lat + dy / M_PER_DEG_LAT),
    lon: round5(CAMP.lon + dx / M_PER_DEG_LON),
    dist,
    where, // lieu de l'oubli, vide si l'objet est avec l'explorateur
    near,
    battery,
    autonomy: Math.floor((battery * 60) / BALISE_DRAIN_H), // minutes
    ok: near && battery >= BALISE_MIN_BATTERY,
  };
}

// Toutes les balises à l'instant t.
export function balises(t) {
  return BALISES.map((d) => balise(d, t));
}

// ---------------------------------------------------------------------------
// Robots et bracelet. Même règle : tout dépend de t, en entiers quand c'est
// possible, sans trigonométrie (positions en lignes droites).
// Spécification : ARCHITECTURE.md §6 et docs/objets.md.

const mod = (a, n) => ((a % n) + n) % n;
// Secondes écoulées depuis minuit, heure de Namibie (UTC+2).
const secOfDay = (t) => mod(t + 7200, 86400);
// Numéro du jour (heure de Namibie).
const dayIndex = (t) => Math.floor((t + 7200) / 86400);
const toLat = (dy) => round5(CAMP.lat + dy / M_PER_DEG_LAT);
const toLon = (dx) => round5(CAMP.lon + dx / M_PER_DEG_LON);

// --- Robot sentinelle CH2019 ------------------------------------------------
// Il fait des rondes sur un carré de 100 m de côté centré sur le camp
// (400 m à 0,5 m/s : un tour en 13 min 20 s) pendant 3 h, puis se recharge
// 1 h aux panneaux solaires. Il signale les serpents qu'il croise.
export const COTES = ['nord', 'est', 'sud', 'ouest'];
const CH_DEMI = 50; // demi-côté du carré (m)
const CH_TOUR = 800; // durée d'un tour (s)
const CH_CYCLE = 4 * 3600, CH_RONDE = 3 * 3600, CH_PHASE = 5400;
const CH_DOCK = { dx: -45, dy: 22 }; // borne de recharge, aux panneaux
const EV_SERPENT = 920;
const SERPENT_FENETRE = 1800, SERPENT_PROBA = 0.05, SERPENT_DUREE = 600;

// Position sur la ronde, s secondes après le départ du coin nord-ouest
// (sens horaire).
function rondePos(s) {
  const p = s / 2; // mètres parcourus (0,5 m/s)
  const c = Math.floor(p / 100), u = p - c * 100;
  const pos = [
    [-CH_DEMI + u, CH_DEMI],
    [CH_DEMI, CH_DEMI - u],
    [CH_DEMI - u, -CH_DEMI],
    [-CH_DEMI, -CH_DEMI + u],
  ][c];
  return { dx: pos[0], dy: pos[1], cote: COTES[c] };
}

// Serpent détecté à t : dans chaque fenêtre de 30 min, 5 % de chances qu'un
// serpent croise la ronde. Il n'est détecté que si CH2019 est en ronde ;
// l'alerte dure 10 min. Renvoie {start, end, dist, cote}, ou des zéros.
function serpentAt(k) {
  if (hash(SEED, EV_SERPENT, k) >= SERPENT_PROBA) return null;
  const start = k * SERPENT_FENETRE + Math.floor(hash(SEED, EV_SERPENT + 1, k) * 20) * 60;
  const m = mod(start + CH_PHASE, CH_CYCLE);
  if (m >= CH_RONDE) return null; // robot en recharge : rien de détecté
  const p = rondePos(m % CH_TOUR);
  return { start, end: start + SERPENT_DUREE, dist: round1(Math.sqrt(p.dx * p.dx + p.dy * p.dy)), cote: p.cote };
}

export function ch2019(t) {
  const m = mod(t + CH_PHASE, CH_CYCLE);
  const ronde = m < CH_RONDE;
  let dx = CH_DOCK.dx, dy = CH_DOCK.dy, cote = 'panneaux';
  if (ronde) ({ dx, dy, cote } = rondePos(m % CH_TOUR));
  dx = round1(dx + noise(510, t) * 2); // flottement GPS : ±1 m
  dy = round1(dy + noise(511, t) * 2);
  const s = serpentAt(Math.floor(t / SERPENT_FENETRE));
  const serpent = s && t >= s.start && t < s.end ? s : { start: 0, end: 0, dist: 0, cote: '' };
  return {
    id: 'CH2019',
    etat: ronde ? 'ronde' : 'recharge',
    cote, // côté de la ronde, ou « panneaux » en recharge
    tour: ronde ? Math.floor(m / CH_TOUR) + 1 : 0,
    lat: toLat(dy),
    lon: toLon(dx),
    dist: round1(Math.sqrt(dx * dx + dy * dy)),
    // 25 points par heure de ronde, 75 points par heure de recharge.
    battery: ronde ? 100 - Math.floor((25 * m) / 3600) : 25 + Math.floor((75 * (m - CH_RONDE)) / 3600),
    // Minutes avant la fin de la ronde (ou avant la reprise, en recharge).
    next: Math.floor(((ronde ? CH_RONDE : CH_CYCLE) - m) / 60),
    serpent,
  };
}

// --- Mule QrX16 -------------------------------------------------------------
// Deux missions possibles par jour (départ 6 h et 17 h), 70 % de chances
// chacune : aller au puits ou à l'hélisurface (45 min), chargement (1 h),
// retour (45 min). Elle rentre avec 40 à 80 kg (eau ou ravitaillement).
export const QRX_SITES = [
  { name: 'puits', dx: -1500, dy: 2000 }, // 2,5 km
  { name: 'hélisurface', dx: 2400, dy: -1800 }, // 3 km
];
const EV_QRX = 940;
const QRX_DEPARTS = [6 * 3600, 17 * 3600];
const QRX_PROBA = 0.7;
const QRX_TRAJET = 2700, QRX_SITE = 3600, QRX_MISSION = 2 * QRX_TRAJET + QRX_SITE;
const QRX_RECHARGE_H = 20; // points par heure au camp

// Mission i (0 matin, 1 soir) du jour d, ou null.
function qrxMission(d, i) {
  const k = d * 2 + i;
  if (hash(SEED, EV_QRX, k) >= QRX_PROBA) return null;
  const site = QRX_SITES[Math.floor(hash(SEED, EV_QRX + 1, k) * QRX_SITES.length)];
  const load = 40 + Math.floor(hash(SEED, EV_QRX + 2, k) * 5) * 10; // 40 à 80 kg
  return { start: d * 86400 - 7200 + QRX_DEPARTS[i], site, load, drain: 10 + load / 10 };
}

export function qrx16(t) {
  const d0 = dayIndex(t);
  let cur = null, last = null;
  for (let d = d0 - 1; d <= d0; d++) {
    for (let i = 0; i < 2; i++) {
      const ms = qrxMission(d, i);
      if (!ms || ms.start > t) continue;
      if (t < ms.start + QRX_MISSION) cur = ms;
      else last = ms;
    }
  }
  let etat = 'camp', site = '', f = 0, charge = 0, battery = 100, retour = 0;
  if (cur) {
    const e = t - cur.start;
    site = cur.site.name;
    retour = cur.start + QRX_MISSION;
    battery = 100 - Math.floor((cur.drain * e) / 3600);
    if (e < QRX_TRAJET) {
      etat = 'aller';
      f = e / QRX_TRAJET;
    } else if (e < QRX_TRAJET + QRX_SITE) {
      etat = 'site';
      f = 1;
      charge = Math.floor((cur.load * (e - QRX_TRAJET)) / QRX_SITE);
    } else {
      etat = 'retour';
      f = 1 - (e - QRX_TRAJET - QRX_SITE) / QRX_TRAJET;
      charge = cur.load;
    }
  } else if (last) {
    const fin = last.start + QRX_MISSION;
    const reste = 100 - Math.floor((last.drain * QRX_MISSION) / 3600);
    battery = Math.min(100, reste + Math.floor((QRX_RECHARGE_H * (t - fin)) / 3600));
  }
  const tx = cur ? cur.site.dx : 0, ty = cur ? cur.site.dy : 0;
  const dx = round1(tx * f + noise(520, t) * 4);
  const dy = round1(ty * f + noise(521, t) * 4);
  return {
    id: 'QrX16',
    etat, // camp, aller, site, retour
    site, // destination de la mission en cours, vide au camp
    lat: toLat(dy),
    lon: toLon(dx),
    dist: round1(Math.sqrt(dx * dx + dy * dy)),
    battery,
    charge, // kg transportés
    retour, // heure d'arrivée au camp (s Unix), 0 au camp
  };
}

// --- Bracelet physio --------------------------------------------------------
// Fréquence cardiaque et température cutanée, selon l'activité de l'heure et
// la chaleur de l'air. Rare « malaise » (coup de chaleur) l'après-midi.
export const ACTIVITES = ['sommeil', 'repos', 'marche', 'travail'];
// Activité prévue pour chaque heure de la journée (heure de Namibie).
const PLANNING = [0, 0, 0, 0, 0, 1, 2, 2, 2, 2, 3, 3, 1, 1, 1, 1, 3, 3, 3, 1, 1, 1, 0, 0];
const FC_BASE = [52, 66, 105, 88];
const SENSOR_FC = 530, SENSOR_PEAU = 531;
const EV_MALAISE = 930;
const MALAISE_PROBA = 0.12, MALAISE_DUREE = 20 * 60;
export const RISQUE = ['faible', 'modéré', 'élevé'];
const BRACELET_DRAIN_H = 3, BRACELET_RECHARGE = 21 * 3600; // rechargé à 21 h

// Malaise du jour d (entre 13 h et 16 h, 20 min), ou null.
function malaiseDay(d) {
  if (hash(SEED, EV_MALAISE, d) >= MALAISE_PROBA) return null;
  const start = d * 86400 - 7200 + 13 * 3600 + Math.floor(hash(SEED, EV_MALAISE + 1, d) * 18) * 600;
  return { start, end: start + MALAISE_DUREE };
}

export function bracelet(t) {
  const act = PLANNING[Math.floor(secOfDay(t) / 3600)];
  const air = airTemp(t);
  const chaud = Math.max(0, air - 30);
  const ml = malaiseDay(dayIndex(t));
  const malaise = ml && t >= ml.start && t < ml.end ? ml : { start: 0, end: 0 };
  let fc = Math.round(FC_BASE[act] + 0.8 * chaud + 8 * noise(SENSOR_FC, t));
  let peau = round1(33.6 + 0.12 * (air - 30) + (act >= 2 ? 0.6 : 0) + 0.4 * noise(SENSOR_PEAU, t));
  if (malaise.start) {
    fc = Math.round(140 + 8 * noise(SENSOR_FC, t));
    peau = round1(38.6 + 0.4 * noise(SENSOR_PEAU, t));
  }
  const risque = peau >= 38 || fc >= 130 ? 2 : peau >= 37 || fc >= 115 ? 1 : 0;
  return {
    fc, // battements par minute
    peau, // °C
    activite: ACTIVITES[act],
    risque,
    battery: 100 - Math.floor((BRACELET_DRAIN_H * mod(secOfDay(t) - BRACELET_RECHARGE, 86400)) / 3600),
    malaise,
  };
}

// --- Mode démo --------------------------------------------------------------
// Instant (s Unix) où commence le prochain événement du type demandé après t,
// ou 0. Le mode démo avance l'horloge jusque-là : navigateur et curl, partis
// de la même seconde, arrivent au même instant, donc aux mêmes valeurs.
export const DEMOS = ['orage', 'sable', 'serpent', 'malaise'];
export function prochain(kind, t) {
  if (kind === 'orage' || kind === 'sable') {
    const pas = kind === 'orage' ? 86400 : 12 * 3600;
    for (let i = 0, s = t; i < 60; i++, s += pas) {
      const ev = kind === 'orage' ? orage(s) : sable(s);
      if (ev.start > t) return ev.start;
    }
  } else if (kind === 'serpent') {
    for (let k = Math.floor(t / SERPENT_FENETRE), n = 0; n < 2000; k++, n++) {
      const s = serpentAt(k);
      if (s && s.start > t) return s.start;
    }
  } else if (kind === 'malaise') {
    for (let d = dayIndex(t), n = 0; n < 200; d++, n++) {
      const ml = malaiseDay(d);
      if (ml && ml.start > t) return ml.start;
    }
  }
  return 0;
}

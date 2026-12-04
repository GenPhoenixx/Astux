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

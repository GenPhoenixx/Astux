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

// Capteurs (identifiants partagés avec twin.go).
export const SENSOR_AIR = 1;

// Température de l'air (°C) au camp, station Oryx. t en secondes Unix (entier).
export function airTemp(t) {
  const h = ((t / 3600 + 2) % 24 + 24) % 24; // heure de Namibie (UTC+2)
  const day = Math.sin((2 * Math.PI * (h - 9)) / 24); // min ~3 h, max ~15 h
  return Math.round((32.5 + 12.5 * day + 2 * noise(SENSOR_AIR, t)) * 10) / 10;
}

// ---------------------------------------------------------------------------
// Balises GPS Tag-Q : une balise posée sur chaque équipement de sortie.
// Chaque balise remonte sa position GPS (d'où la distance au sac et donc la
// présence), sa batterie et sa température interne.
// Tout est calculé à partir de t : aucune donnée stockée ni échangée.

// Position du sac de sortie (au camp), en degrés décimaux.
export const CAMP = { lat: -24.73412, lon: 15.29285 };
const M_PER_DEG_LAT = 111320; // mètres par degré de latitude
const M_PER_DEG_LON = 101120; // mètres par degré de longitude à -24,7° (cos fixé : pas de trigo à comparer)

// Un objet est « dans le sac » s'il est à 3 m ou moins de celui-ci.
export const TAG_PRESENT_M = 3;
// Batterie minimale pour partir.
export const TAG_MIN_BATTERY = 50;

// Fenêtre d'oubli : toutes les 30 min, chaque balise a une chance d'avoir été
// laissée ailleurs dans le camp (scénario déterministe, identique pour tous).
const TAG_WINDOW = 1800;
const TAG_FORGET = 0.08;

// Endroits du camp où un objet peut être oublié (décalage en mètres, est/nord).
export const SPOTS = [
  { name: 'tente', dx: 12, dy: -8 },
  { name: 'atelier', dx: -25, dy: 14 },
  { name: 'panneaux', dx: 40, dy: 30 },
  { name: 'abri QrX16', dx: -60, dy: -35 },
];

// period : durée entre deux recharges (s) ; phase : décalage du cycle ;
// drain : points de batterie perdus sur un cycle (la balise d'une gourde
// consomme peu, une radio beaucoup).
export const TAGS = [
  { id: 1, name: 'Radio VHF', period: 40 * 3600, phase: 11 * 3600, drain: 80 },
  { id: 2, name: 'Téléphone sat.', period: 30 * 3600, phase: 3 * 3600, drain: 70 },
  { id: 3, name: 'Gourde 1', period: 20 * 86400, phase: 5 * 86400, drain: 25 },
  { id: 4, name: 'Gourde 2', period: 20 * 86400, phase: 12 * 86400, drain: 25 },
  { id: 5, name: 'Trousse de secours', period: 25 * 86400, phase: 2 * 86400, drain: 30 },
  { id: 6, name: 'Lampe frontale', period: 18 * 3600, phase: 7 * 3600, drain: 70 },
];

const round1 = (x) => Math.round(x * 10) / 10;
const round5 = (x) => Math.round(x * 1e5) / 1e5;

// État d'une balise à l'instant t (secondes Unix, entier).
export function tag(def, t) {
  const w = Math.floor(t / TAG_WINDOW);
  const forgotten = hash(SEED, 100 + def.id, w) < TAG_FORGET;
  let dx = round1(noise(300 + def.id, t) * 2); // flottement GPS dans le sac
  let dy = round1(noise(400 + def.id, t) * 2);
  let where = 'dans le sac';
  if (forgotten) {
    const s = SPOTS[Math.floor(hash(SEED, 150 + def.id, w) * SPOTS.length)];
    dx = round1(s.dx + dx);
    dy = round1(s.dy + dy);
    where = s.name;
  }
  const dist = round1(Math.sqrt(dx * dx + dy * dy));
  const present = dist <= TAG_PRESENT_M;
  // Décharge linéaire, recharge complète au début de chaque cycle (entiers).
  const m = (((t + def.phase) % def.period) + def.period) % def.period;
  const battery = 100 - Math.floor((def.drain * m) / def.period);
  // Dans le sac à l'ombre : air + 2 °C ; oublié au soleil : air + 6 °C.
  const temp = round1(airTemp(t) + (present ? 2 : 6) + noise(200 + def.id, t));
  return {
    id: def.id,
    name: def.name,
    lat: round5(CAMP.lat + dy / M_PER_DEG_LAT),
    lon: round5(CAMP.lon + dx / M_PER_DEG_LON),
    dist,
    where,
    present,
    battery,
    temp,
    ok: present && battery >= TAG_MIN_BATTERY,
  };
}

// Toutes les balises à l'instant t.
export function tags(t) {
  return TAGS.map((d) => tag(d, t));
}

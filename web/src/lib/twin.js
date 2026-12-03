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

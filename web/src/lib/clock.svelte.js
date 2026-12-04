// Horloge globale unique (une seule minuterie pour toute l'appli : économie
// mémoire/CPU). Les vues lisent `clock.now` (secondes Unix entières).
//
// Mode démo (?demo=orage|sable|serpent|malaise dans l'URL) : l'horloge est
// avancée jusqu'à 1 min après le début du prochain événement de ce type,
// exactement comme `curl <site>?demo=…` (même calcul dans twin.go).
import { DEMOS, prochain } from './twin.js';

let timer = null;
let subscribers = 0;

const wall = () => Math.floor(Date.now() / 1000);
const kind = new URLSearchParams(location.search).get('demo');
const t0 = wall();
const cible = DEMOS.includes(kind) ? prochain(kind, t0) : 0;

// Décalage (s) ajouté à l'heure réelle ; 0 hors mode démo.
export const demo = cible ? { kind, offset: cible + 60 - t0 } : null;
const offset = demo ? demo.offset : 0;

export const clock = $state({ now: wall() + offset });

// À appeler dans un $effect : démarre l'horloge au premier abonné et
// l'arrête au dernier (renvoie la fonction de nettoyage).
export function useClock() {
  if (subscribers++ === 0) {
    timer = setInterval(() => (clock.now = wall() + offset), 1000);
  }
  return () => {
    if (--subscribers === 0) clearInterval(timer);
  };
}

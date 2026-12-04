// Horloge globale unique (une seule minuterie pour toute l'appli : économie
// mémoire/CPU). Les vues lisent `clock.now` (secondes Unix entières).
//
// Simulation (« simuler un dépassement ») : l'horloge du jumeau est avancée
// jusqu'au prochain événement choisi, exactement comme côté curl (même
// calcul dans twin.go), donc les deux affichent les mêmes valeurs.
// - `?demo=orage|sable|serpent|malaise` dans l'URL : pour cet onglet seulement ;
// - sinon, simulation partagée du serveur (bouton du site ou
//   `curl -d evenement=… <site>/demo`), relue toutes les 10 s sur /api/demo.
import { DEMOS, prochain } from './twin.js';

const RELECTURE = 10; // secondes entre deux lectures de /api/demo

let timer = null;
let subscribers = 0;
let ticks = 0;

const wall = () => Math.floor(Date.now() / 1000);
const kind = new URLSearchParams(location.search).get('demo');
const t0 = wall();
const cible = DEMOS.includes(kind) ? prochain(kind, t0) : 0;

// kind vide : temps réel. until : fin de la simulation partagée (0 pour ?demo=).
export const demo = $state(
  cible ? { kind, offset: cible + 60 - t0, until: 0, url: true } : { kind: '', offset: 0, until: 0, url: false },
);

export const clock = $state({ now: wall() + demo.offset });

function appliquer(d) {
  if (demo.url) return; // ?demo= l'emporte
  demo.kind = d.kind || '';
  demo.offset = d.kind ? d.offset : 0;
  demo.until = d.kind ? d.until : 0;
  clock.now = wall() + demo.offset;
}

async function relire() {
  if (demo.url) return;
  try {
    const r = await fetch('/api/demo', { cache: 'no-store' });
    if (r.ok) appliquer(await r.json());
  } catch {
    // hors ligne : on garde le dernier état connu
  }
}

// Lance (kind) ou arrête ('stop') la simulation partagée, pour tous les écrans.
export async function simuler(k) {
  const r = await fetch('/api/demo', { method: 'POST', body: new URLSearchParams({ evenement: k }) });
  const d = await r.json();
  if (!r.ok) throw new Error(d.error || 'simulation refusée');
  appliquer(d);
}

function tick() {
  if (demo.until && wall() >= demo.until) appliquer({ kind: '' });
  clock.now = wall() + demo.offset;
  if (++ticks % RELECTURE === 0) relire();
}

// À appeler dans un $effect : démarre l'horloge au premier abonné et
// l'arrête au dernier (renvoie la fonction de nettoyage).
export function useClock() {
  if (subscribers++ === 0) {
    relire();
    timer = setInterval(tick, 1000);
  }
  return () => {
    if (--subscribers === 0) clearInterval(timer);
  };
}

// Horloge globale unique (une seule minuterie pour toute l'appli : économie
// mémoire/CPU). Les vues lisent `clock.now` (secondes Unix entières).
let timer = null;
let subscribers = 0;

export const clock = $state({ now: Math.floor(Date.now() / 1000) });

// À appeler dans un $effect : démarre l'horloge au premier abonné et
// l'arrête au dernier (renvoie la fonction de nettoyage).
export function useClock() {
  if (subscribers++ === 0) {
    timer = setInterval(() => (clock.now = Math.floor(Date.now() / 1000)), 1000);
  }
  return () => {
    if (--subscribers === 0) clearInterval(timer);
  };
}

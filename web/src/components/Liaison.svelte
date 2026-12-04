<script>
  // Présence de l'autre rôle (awareness Yjs) et nature réelle du lien :
  // « QG en ligne » ne s'affiche que si le QG est vraiment joignable.
  import { p2p } from '../lib/p2p.svelte.js';

  let { cible } = $props(); // rôle attendu en face : 'qg' | 'explorateur'

  const NOMS = { qg: 'QG', explorateur: 'Explorateur' };
  const LIENS = { direct: 'liaison directe', onglet: 'même navigateur', relais: 'via un autre appareil' };
  const RANG = { direct: 0, onglet: 1, relais: 2 };

  // Le meilleur lien si l'autre rôle est ouvert sur plusieurs appareils.
  const pair = $derived(
    p2p.pairs.filter((x) => x.role === cible).sort((a, b) => RANG[a.lien] - RANG[b.lien])[0],
  );
  const attente = $derived(
    !p2p.code ? 'déconnecté' : p2p.signal ? 'en attente' : 'mise en relation injoignable',
  );
</script>

<p class="liaison">
  <b><span class="point" class:off={!pair} aria-hidden="true"></span>{NOMS[cible]} {pair ? 'en ligne' : 'hors ligne'}</b>
  <span class="mono">
    {pair ? `${LIENS[pair.lien]}${pair.actif ? '' : ' · en arrière-plan'}` : `${attente} · saisies gardées ici`}
    · mission {p2p.code ?? '—'}{p2p.chiffre ? ' · chiffrée' : ''}
  </span>
</p>

<style>
  .liaison { display: flex; flex-wrap: wrap; align-items: center; gap: 4px 16px; }
  b { display: flex; align-items: center; gap: 8px; font-size: 17px; font-weight: 600; }
  .point { width: 10px; height: 10px; border-radius: 50%; background: var(--ink); }
  .point.off { background: transparent; border: 2px solid var(--accent-text); }
  .mono { font-size: 13px; color: var(--ink2); }
</style>

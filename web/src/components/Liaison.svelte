<script>
  // Présence de l'autre rôle (awareness Yjs) et nature réelle du lien :
  // « QG en direct ● » ne s'affiche que si le QG est vraiment joignable.
  // Vue minimale de test : l'IHM l'intégrera à l'en-tête du design.
  import { p2p } from '../lib/p2p.svelte.js';

  let { cible } = $props(); // rôle attendu en face : 'qg' | 'explorateur'

  const NOMS = { qg: 'QG', explorateur: 'Explorateur' };
  const LIENS = { direct: 'liaison directe WebRTC', onglet: 'même navigateur', relais: 'via un autre appareil' };
  const RANG = { direct: 0, onglet: 1, relais: 2 };

  // Le meilleur lien si l'autre rôle est ouvert sur plusieurs appareils.
  const pair = $derived(
    p2p.pairs.filter((x) => x.role === cible).sort((a, b) => RANG[a.lien] - RANG[b.lien])[0],
  );
  const attente = $derived(
    !p2p.code ? 'déconnecté' : p2p.signal ? 'en attente' : 'serveur de mise en relation injoignable',
  );
</script>

<p class="liaison" class:off={!pair}>
  {#if pair}
    <b>{NOMS[cible]} en direct ●</b>
    <span>{LIENS[pair.lien]}{pair.actif ? '' : ' · appli en arrière-plan'}</span>
  {:else}
    <b>{NOMS[cible]} hors ligne ○</b>
    <span>{attente} · saisies gardées sur cet appareil</span>
  {/if}
  <span class="mono">
    mission {p2p.code ?? '—'}{p2p.chiffre ? ' · chiffrée' : ''}
  </span>
</p>

<style>
  .liaison { display: flex; flex-wrap: wrap; gap: 0 10px; align-items: baseline; margin: 0 0 8px; }
  .off b { color: var(--warn); }
  span { color: var(--muted); font-size: 0.9rem; }
  .mono { font-variant-numeric: tabular-nums; font-size: 0.8rem; }
</style>

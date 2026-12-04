<script>
  // Messages Explorateur <-> QG, de navigateur à navigateur (Y.Array partagé,
  // 100 derniers gardés).
  import { p2p, envoyer, MAX_MESSAGES, MAX_TEXTE } from '../lib/p2p.svelte.js';

  let { destinataire, max = MAX_MESSAGES } = $props(); // destinataire : 'qg' | 'explorateur'

  const NOMS = { qg: 'QG', explorateur: 'Explorateur' };
  let texte = $state('');

  const liste = $derived(p2p.messages.slice(-max));
  const enLigne = $derived(p2p.pairs.some((x) => x.role === destinataire));
  const pour = $derived(destinataire === 'qg' ? 'au QG' : "à l'explorateur");
  const hm = (s) =>
    new Date(s * 1000).toLocaleTimeString('fr-FR', { timeZone: 'Africa/Windhoek', hour: '2-digit', minute: '2-digit' });

  function soumettre(e) {
    e.preventDefault();
    if (envoyer(texte)) texte = '';
  }
</script>

<section class="card" aria-label="Messages">
  <div class="chead c-grey">
    <span class="lbl">Messages · direct, sans serveur</span>
    <span class="tag out">{p2p.messages.length}</span>
  </div>
  {#if liste.length === 0}
    <p class="sub">{p2p.pret ? 'Aucun message.' : 'Chargement de la copie locale…'}</p>
  {:else}
    <ol class="msgs" role="log" aria-live="polite">
      {#each liste as m (m.id)}
        <li><span class="mono sub">{hm(m.t)}</span><span><b>{NOMS[m.de]}</b> — {m.texte}</span></li>
      {/each}
    </ol>
  {/if}
  <form class="send" onsubmit={soumettre}>
    <label><span class="lbl">Message {pour}</span>
      <input bind:value={texte} maxlength={MAX_TEXTE} placeholder="Écrire…" autocomplete="off" />
    </label>
    <button class="primary" disabled={!texte.trim() || !p2p.code}>Envoyer</button>
  </form>
  <span class="foot">
    {enLigne ? 'direct, de navigateur à navigateur' : `${NOMS[destinataire]} hors ligne : le message partira à la reconnexion`}
  </span>
</section>

<style>
  .msgs { list-style: none; margin: 0; padding: 0; display: flex; flex-direction: column; gap: 8px; font-size: 17px; line-height: 1.35; }
  .msgs li { display: grid; grid-template-columns: 44px minmax(0, 1fr); gap: 10px; overflow-wrap: anywhere; }
  .msgs .sub { padding-top: 3px; }
  .send { display: flex; align-items: flex-end; gap: 8px; }
  .send label { flex: 1; display: flex; flex-direction: column; gap: 6px; min-width: 0; }
  .send button { min-height: 48px; }
</style>

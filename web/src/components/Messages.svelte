<script>
  // Messages Explorateur <-> QG, de navigateur à navigateur (Y.Array partagé,
  // 100 derniers gardés). Vue minimale de test : l'IHM la remplacera par le
  // widget Messages du design.
  import { p2p, envoyer, MAX_MESSAGES, MAX_TEXTE } from '../lib/p2p.svelte.js';

  let { destinataire, max = MAX_MESSAGES } = $props(); // destinataire : 'qg' | 'explorateur'

  const NOMS = { qg: 'QG', explorateur: 'Explorateur' };
  let texte = $state('');

  const liste = $derived(p2p.messages.slice(-max));
  const enLigne = $derived(p2p.pairs.some((x) => x.role === destinataire));
  const hm = (s) =>
    new Date(s * 1000).toLocaleTimeString('fr-FR', { timeZone: 'Africa/Windhoek', hour: '2-digit', minute: '2-digit' });

  function soumettre(e) {
    e.preventDefault();
    if (envoyer(texte)) texte = '';
  }
</script>

<section>
  <h2>Messages <span>direct, sans serveur</span></h2>
  {#if liste.length === 0}
    <p class="note">{p2p.pret ? 'Aucun message.' : 'Chargement de la copie locale…'}</p>
  {:else}
    <ol>
      {#each liste as m (m.id)}
        <li class:moi={m.de === p2p.role}>
          <span class="mono">{hm(m.t)} · {NOMS[m.de]}</span>
          <span class="texte">{m.texte}</span>
        </li>
      {/each}
    </ol>
  {/if}
  <form onsubmit={soumettre}>
    <input
      bind:value={texte}
      maxlength={MAX_TEXTE}
      placeholder="Message {destinataire === 'qg' ? 'au QG' : "à l'explorateur"}"
      aria-label="Message {destinataire === 'qg' ? 'au QG' : "à l'explorateur"}"
      autocomplete="off"
    />
    <button class="primary" disabled={!texte.trim() || !p2p.code}>Envoyer</button>
  </form>
  {#if !enLigne}
    <p class="note">{NOMS[destinataire]} hors ligne : le message partira dès que vous serez connectés tous les deux.</p>
  {/if}
</section>

<style>
  h2 { display: flex; justify-content: space-between; font-size: 1.1rem; margin: 24px 0 8px; }
  h2 span { color: var(--muted); font-size: 0.85rem; font-weight: 400; }
  ol { list-style: none; margin: 0; padding: 0; }
  li { display: grid; gap: 2px; padding: 10px 0; border-top: 1px solid #333; }
  li.moi .mono { color: var(--accent); }
  .mono { font-variant-numeric: tabular-nums; font-size: 0.85rem; color: var(--muted); }
  .texte { overflow-wrap: anywhere; }
  form { display: flex; gap: 8px; margin-top: 12px; }
  input {
    flex: 1; min-width: 0; min-height: 56px; padding: 0 12px; font: inherit;
    color: var(--fg); background: transparent; border: 2px solid var(--muted); border-radius: 12px;
  }
  button:disabled { opacity: 0.4; cursor: default; }
  .note { color: var(--muted); font-size: 0.85rem; }
</style>

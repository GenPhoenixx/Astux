<script>
  // « Simuler un dépassement » (défi Ctrl+Alt+Lab) : avance l'horloge du jumeau
  // jusqu'au prochain événement choisi, pour tous les écrans (site et curl)
  // pendant 8 min. Même effet que `curl -d evenement=serpent <site>/demo`.
  import { demo, simuler } from '../lib/clock.svelte.js';

  const CHOIX = [
    { k: 'serpent', nom: 'Serpent', objet: 'CH2019' },
    { k: 'malaise', nom: 'Malaise', objet: 'bracelet' },
    { k: 'orage', nom: 'Orage', objet: 'station Oryx' },
    { k: 'sable', nom: 'Vent de sable', objet: 'station Oryx' },
  ];
  let occupe = $state(false);
  let erreur = $state('');

  const hm = (s) =>
    new Date(s * 1000).toLocaleTimeString('fr-FR', { timeZone: 'Africa/Windhoek', hour: '2-digit', minute: '2-digit' });

  async function lancer(k) {
    occupe = true;
    erreur = '';
    try {
      await simuler(k);
    } catch (e) {
      erreur = e.message;
    } finally {
      occupe = false;
    }
  }
</script>

<section class="card" aria-label="Simuler un dépassement">
  <div class="chead {demo.kind ? 'c-coral' : 'c-grey'}">
    <span class="lbl">Simuler un dépassement</span>
    {#if demo.kind}<span class="mono" style="font-size:12px;font-weight:600">EN COURS</span>{/if}
  </div>
  <p class="sub">Avance l'horloge du jumeau au prochain événement, pour tous les écrans (site et terminal) pendant 8 min.</p>
  {#if demo.url}
    <p class="rd">Simulation de cet onglet : {demo.kind} (<span class="mono">?demo={demo.kind}</span> dans l'adresse).</p>
  {:else}
    <div class="choix">
      {#each CHOIX as c (c.k)}
        <button class="lien" class:actif={demo.kind === c.k} disabled={occupe} onclick={() => lancer(c.k)}>
          {c.nom}<small>{c.objet}</small>
        </button>
      {/each}
    </div>
    {#if demo.kind}
      <div class="etat">
        <span class="rd">{demo.kind} simulé jusqu'à {hm(demo.until)}</span>
        <button class="primary" disabled={occupe} onclick={() => lancer('stop')}>Temps réel</button>
      </div>
    {/if}
  {/if}
  {#if erreur}<p class="warn">{erreur}</p>{/if}
  <span class="foot">aussi en terminal : curl -d evenement=serpent {location.host}/demo</span>
</section>

<style>
  .choix { display: grid; grid-template-columns: repeat(2, minmax(0, 1fr)); gap: 8px; }
  .choix button { display: flex; flex-direction: column; align-items: flex-start; justify-content: center; min-height: 56px; padding: 6px 12px; text-align: left; }
  .choix small { font-weight: 400; font-size: 13px; color: var(--ink2); }
  .choix button.actif { background: var(--btn); border-color: var(--btn); color: var(--onbtn); }
  .choix button.actif small { color: inherit; }
  .etat { display: flex; justify-content: space-between; align-items: center; gap: 12px; }
  .foot { overflow-wrap: anywhere; }
</style>

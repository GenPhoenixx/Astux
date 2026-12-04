<script>
  // Bracelet physio de l'explorateur (jumeau numérique). Mêmes valeurs que
  // `curl <site>/sante`, calculées sur ce téléphone.
  // Vue minimale de test : l'IHM la remplacera par le widget du design.
  import { bracelet, RISQUE } from '../lib/twin.js';

  let { now } = $props();

  const p = $derived(bracelet(now));
</script>

<section>
  <h2>Explorateur <span class:ko={p.risque > 0}>risque {RISQUE[p.risque]}</span></h2>
  {#if p.malaise.start}
    <p class="danger">Malaise suspecté : FC {p.fc}, peau {p.peau.toFixed(1)} °C. Ombre, eau, prévenir le QG</p>
  {/if}
  <dl>
    <dt>Cœur</dt><dd>{p.fc} bpm</dd>
    <dt>Peau</dt><dd>{p.peau.toFixed(1)} °C</dd>
    <dt>Activité</dt><dd>{p.activite}</dd>
    <dt>Bracelet</dt><dd class:ko={p.battery < 30}>{p.battery} %</dd>
  </dl>
</section>

<style>
  h2 { display: flex; justify-content: space-between; font-size: 1.1rem; margin: 24px 0 8px; }
  .ko { color: var(--warn); }
  .danger { color: var(--warn); font-weight: 700; }
  dl { display: grid; grid-template-columns: auto 1fr; gap: 6px 16px; margin: 8px 0; }
  dt { color: var(--muted); }
  dd { margin: 0; font-variant-numeric: tabular-nums; }
</style>

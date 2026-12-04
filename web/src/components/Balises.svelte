<script>
  // Balises GPS B1 à B6 (jumeau numérique). Mêmes valeurs que
  // `curl <site>/sortie`, calculées sur ce téléphone.
  // Vue minimale de test : l'IHM la remplacera par le widget du design.
  import { balises, BALISE_MIN_BATTERY } from '../lib/twin.js';

  let { now } = $props();

  const liste = $derived(balises(now));
  const pretes = $derived(liste.filter((g) => g.ok).length);
  const duree = (min) => `${Math.floor(min / 60)} h ${String(min % 60).padStart(2, '0')}`;
</script>

<section>
  <h2>
    Balises GPS
    <span class:ko={pretes < liste.length}>
      {pretes === liste.length ? 'Prêt' : 'Pas prêt'} {pretes}/{liste.length}
    </span>
  </h2>
  <ul>
    {#each liste as g (g.id)}
      <li class:ko={!g.ok}>
        <span class="nom"><b>{g.id}</b> {g.name}</span>
        <span class="mono">{g.battery} % · {duree(g.autonomy)}</span>
        <span class="pos">
          {g.near ? "avec l'explorateur" : `à ${Math.round(g.dist)} m, ${g.where} · hors du sac`}
          {#if g.battery < BALISE_MIN_BATTERY}· à recharger{/if}
        </span>
      </li>
    {/each}
  </ul>
  <p class="note">Positions et batteries calculées sur ce téléphone</p>
</section>

<style>
  h2 { display: flex; justify-content: space-between; font-size: 1.1rem; margin: 24px 0 8px; }
  h2 .ko { color: var(--warn); }
  ul { list-style: none; margin: 0; padding: 0; }
  li { display: grid; grid-template-columns: 1fr auto; gap: 2px 12px; padding: 10px 0; border-top: 1px solid #333; }
  li.ko .pos { color: var(--warn); }
  .mono { font-variant-numeric: tabular-nums; }
  .pos { grid-column: 1 / -1; color: var(--muted); font-size: 0.9rem; }
  .note { color: var(--muted); font-size: 0.85rem; }
</style>

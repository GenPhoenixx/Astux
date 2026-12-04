<script>
  // Sac de sortie d'après les balises GPS Tag-Q (jumeau numérique).
  // Mêmes valeurs que `curl <site>/sortie`, calculées sur ce téléphone.
  // Vue minimale de test : l'IHM la remplacera par la vue Sortie du design.
  import { tags, TAG_MIN_BATTERY } from '../lib/twin.js';

  // seulementProblemes : gestion par exception (cockpit) ou liste complète (sortie).
  let { now, seulementProblemes = false } = $props();

  const liste = $derived(tags(now));
  const prets = $derived(liste.filter((g) => g.ok).length);
  const visibles = $derived(seulementProblemes ? liste.filter((g) => !g.ok) : liste);
</script>

<section>
  <h2>
    Sac de sortie
    <span class:ko={prets < liste.length}>
      {prets === liste.length ? 'Prêt' : 'Pas prêt'} {prets}/{liste.length}
    </span>
  </h2>
  <ul>
    {#each visibles as g (g.id)}
      <li class:ko={!g.ok}>
        <span class="nom">{g.present ? '☑' : '☐'} {g.name}</span>
        <span class="mono">{g.battery} % · {g.temp.toFixed(1)} °C</span>
        <span class="pos">
          {g.present ? 'dans le sac' : `${g.where}, ${Math.round(g.dist)} m`}
          {#if !g.present}· absent{/if}
          {#if g.battery < TAG_MIN_BATTERY}· à recharger{/if}
        </span>
      </li>
    {/each}
  </ul>
  <p class="note">Balises GPS Tag-Q · calculé sur ce téléphone</p>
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

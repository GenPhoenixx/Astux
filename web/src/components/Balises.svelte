<script>
  // Balises GPS B1 à B6 (jumeau numérique). Mêmes valeurs que
  // `curl <site>/sortie`, calculées sur ce téléphone.
  import { balises, BALISE_MIN_BATTERY } from '../lib/twin.js';

  let { now } = $props();

  const liste = $derived(balises(now));
  const aRegler = $derived(liste.filter((g) => !g.ok));
  const pretes = $derived(liste.filter((g) => g.ok));
  const duree = (min) => `${Math.floor(min / 60)} h ${String(min % 60).padStart(2, '0')}`;
  const barre = (n, total) => '[' + '#'.repeat(n) + '-'.repeat(total - n) + ']';
  const probleme = (g) =>
    [g.battery < BALISE_MIN_BATTERY ? `${g.battery} % · il faut ${BALISE_MIN_BATTERY} %` : '', g.near ? '' : `${Math.round(g.dist)} m · ${g.where}`]
      .filter(Boolean)
      .join(' · ');
</script>

<section class="card" aria-label="Balises GPS">
  <div class="chead c-blue">
    <span class="lbl">Balises GPS · position et batterie</span>
    <span class="mono" style="font-size:13px;font-weight:600">{pretes.length}/{liste.length}</span>
  </div>
  <div class="verdict" class:pret={aRegler.length === 0}>
    <span class="vt">{aRegler.length === 0 ? 'Prêt' : 'Pas prêt'}</span>
    <span class="mono" style="font-size:14px;font-weight:600">{barre(pretes.length, liste.length)} {pretes.length}/{liste.length} prêtes</span>
  </div>
  {#if aRegler.length}
    <div>
      <div class="sec"><span class="lbl">À régler</span><span class="lbl">{aRegler.length}</span></div>
      {#each aRegler as g (g.id)}
        <div class="row">
          <span class="bang" aria-hidden="true">!</span>
          <span class="rt"><span class="rm">{g.name}</span><span class="rd">{g.id} · {probleme(g)}</span></span>
          <span class="rr warn">{g.near ? 'à recharger' : 'hors du sac'}</span>
        </div>
      {/each}
    </div>
  {/if}
  <div>
    <div class="sec"><span class="lbl">Prêtes</span><span class="lbl">{pretes.length}</span></div>
    {#each pretes as g (g.id)}
      <div class="row">
        <span class="ok" aria-hidden="true">✓</span>
        <span class="rt"><span class="rm">{g.name}</span><span class="rd">{g.id} · {g.battery} % · {duree(g.autonomy)}</span></span>
      </div>
    {/each}
  </div>
  <span class="foot">positions et batteries calculées sur ce téléphone</span>
</section>

<style>
  .sec { display: flex; justify-content: space-between; padding-bottom: 4px; border-bottom: 1px solid var(--hair); }
  .rr { font-family: var(--font-text); font-size: 14px; }
</style>

<script>
  // Robots CH2019 (sentinelle) et QrX16 (mule), jumeau numérique.
  // Mêmes valeurs que `curl <site>/robots`, calculées sur ce téléphone.
  // Vue minimale de test : l'IHM la remplacera par le widget du design.
  import { ch2019, qrx16 } from '../lib/twin.js';

  let { now } = $props();

  const c = $derived(ch2019(now));
  const q = $derived(qrx16(now));
  const hm = (s) =>
    new Date(s * 1000).toLocaleTimeString('fr-FR', { timeZone: 'Africa/Windhoek', hour: '2-digit', minute: '2-digit' });
  const duree = (min) => `${Math.floor(min / 60)} h ${String(min % 60).padStart(2, '0')}`;
  const mule = $derived(
    {
      camp: q.battery < 100 ? 'au camp, en charge' : 'au camp, prête',
      aller: `vers ${q.site} (${(q.dist / 1000).toFixed(1)} km)`,
      site: `${q.site} : ${q.charge} kg chargés`,
      retour: `retour de ${q.site}, ${q.charge} kg`,
    }[q.etat],
  );
</script>

<section>
  <h2>Robots</h2>
  {#if c.serpent.start}
    <p class="danger">Serpent détecté par CH2019 côté {c.serpent.cote}, à {Math.round(c.serpent.dist)} m du camp</p>
  {/if}
  <dl>
    <dt>CH2019</dt>
    <dd>
      {c.etat === 'ronde' ? `ronde côté ${c.cote}, tour ${c.tour}` : 'en recharge aux panneaux'}
      <span class="muted">· {c.battery} % · {c.etat === 'ronde' ? 'fin' : 'reprise'} dans {duree(c.next)}</span>
    </dd>
    <dt>QrX16</dt>
    <dd>
      {mule}
      <span class="muted">· {q.battery} %{q.retour ? ` · retour ${hm(q.retour)}` : ''}</span>
    </dd>
  </dl>
</section>

<style>
  h2 { font-size: 1.1rem; margin: 24px 0 8px; }
  dl { display: grid; grid-template-columns: auto 1fr; gap: 6px 16px; margin: 8px 0; }
  dt { font-weight: 700; }
  dd { margin: 0; font-variant-numeric: tabular-nums; }
  .muted { color: var(--muted); }
  .danger { color: var(--warn); font-weight: 700; }
</style>

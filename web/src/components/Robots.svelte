<script>
  // Robots CH2019 (sentinelle) et QrX16 (mule), jumeau numérique.
  // Mêmes valeurs que `curl <site>/robots`, calculées sur ce téléphone.
  import { ch2019, qrx16 } from '../lib/twin.js';

  let { now } = $props();

  const c = $derived(ch2019(now));
  const q = $derived(qrx16(now));
  const hm = (s) =>
    new Date(s * 1000).toLocaleTimeString('fr-FR', { timeZone: 'Africa/Windhoek', hour: '2-digit', minute: '2-digit' });
  const duree = (min) => `${Math.floor(min / 60)} h ${String(min % 60).padStart(2, '0')}`;
  const mule = $derived(
    {
      camp: q.battery < 100 ? 'Au camp, en charge' : 'Au camp, prête',
      aller: `Vers ${q.site} · ${(q.dist / 1000).toFixed(1).replace('.', ',')} km`,
      site: `${q.site.charAt(0).toUpperCase() + q.site.slice(1)} · ${q.charge} kg chargés`,
      retour: `Retour de ${q.site} · ${q.charge} kg`,
    }[q.etat],
  );
</script>

<section class="card" aria-label="Robots">
  <div class="chead {c.serpent.start ? 'c-coral' : 'c-sky'}">
    <span class="lbl">Robots · CH2019 · QrX16</span>
    {#if c.serpent.start}<span class="mono" style="font-size:12px;font-weight:600">SERPENT</span>{/if}
  </div>
  <div>
    {#if c.serpent.start}
      <div class="row">
        <span class="bang" aria-hidden="true">!</span>
        <span class="rt"><span class="rm warn">Serpent détecté</span><span class="rd">côté {c.serpent.cote} · {Math.round(c.serpent.dist)} m du camp · {hm(c.serpent.start)}</span></span>
      </div>
    {/if}
    <div class="row">
      <span class="tag out">CH2019</span>
      <span class="rt">
        <span class="rm">{c.etat === 'ronde' ? `Ronde côté ${c.cote}, tour ${c.tour}` : 'En recharge aux panneaux'}</span>
        <span class="rd">sentinelle · {c.etat === 'ronde' ? 'fin' : 'reprise'} dans {duree(c.next)}</span>
      </span>
      <span class="rr" class:warn={c.battery < 30}>{c.battery} %</span>
    </div>
    <div class="row">
      <span class="tag out">QrX16</span>
      <span class="rt">
        <span class="rm">{mule}</span>
        <span class="rd">mule{q.retour ? ` · retour au camp ${hm(q.retour)}` : ' · départs 06:00 et 17:00'}</span>
      </span>
      <span class="rr">{q.battery} %</span>
    </div>
  </div>
  <span class="foot">positions calculées sur ce téléphone</span>
</section>

<style>
  .tag.out { width: 64px; color: var(--ink2); }
</style>

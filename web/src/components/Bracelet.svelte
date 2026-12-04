<script>
  // Bracelet physio de l'explorateur (jumeau numérique). Mêmes valeurs que
  // `curl <site>/sante`, calculées sur ce téléphone.
  import { bracelet, RISQUE } from '../lib/twin.js';

  let { now } = $props();

  const p = $derived(bracelet(now));
</script>

<section class="card" aria-label="Bracelet physio">
  <div class="chead {p.risque ? 'c-coral' : 'c-grey'}">
    <span class="lbl">Explorateur · bracelet physio</span>
    <span class="mono" style="font-size:12px;font-weight:600">risque {RISQUE[p.risque]}</span>
  </div>
  {#if p.malaise.start}
    <div class="row">
      <span class="bang" aria-hidden="true">!</span>
      <span class="rt"><span class="rm warn">Malaise suspecté</span><span class="rd">ombre, eau, prévenir le QG</span></span>
    </div>
  {/if}
  <div class="tiles">
    <div class="tile"><span class="ico i1" aria-hidden="true"><svg width="22" height="22" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2.2" stroke-linecap="round" stroke-linejoin="round"><path d="M20.8 4.6a5.5 5.5 0 0 0-7.8 0L12 5.7l-1-1.1a5.5 5.5 0 0 0-7.8 7.8l1 1.1L12 21l7.8-7.5 1-1.1a5.5 5.5 0 0 0 0-7.8z"/></svg></span><div><span class="lbl">Cœur</span><span class="mid" class:warn={p.fc >= 115}>{p.fc}<small> bpm</small></span></div></div>
    <div class="tile"><span class="ico i2" aria-hidden="true"><svg width="22" height="22" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2.2" stroke-linecap="round" stroke-linejoin="round"><path d="M10 14V5a2 2 0 0 1 4 0v9a4 4 0 1 1-4 0z"/></svg></span><div><span class="lbl">Peau</span><span class="mid" class:warn={p.peau >= 37}>{p.peau.toFixed(1).replace('.', ',')}<small>°</small></span></div></div>
    <div class="tile"><span class="ico i3" aria-hidden="true"><svg width="22" height="22" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2.2" stroke-linecap="round" stroke-linejoin="round"><circle cx="13" cy="4" r="2"/><path d="M8 21l3-6 3 3v3M6 12l3-4h4l3 3 3 1"/></svg></span><div><span class="lbl">Activité</span><span class="mid" style="font-family:var(--font-text);font-size:20px">{p.activite}</span></div></div>
    <div class="tile"><span class="ico i4" aria-hidden="true"><svg width="22" height="22" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2.2" stroke-linecap="round" stroke-linejoin="round"><rect x="3" y="7" width="16" height="10" rx="2"/><path d="M22 11v2"/></svg></span><div><span class="lbl">Bracelet</span><span class="mid" class:warn={p.battery < 30}>{p.battery}<small> %</small></span></div></div>
  </div>
  <span class="foot">mesures calculées sur ce téléphone</span>
</section>

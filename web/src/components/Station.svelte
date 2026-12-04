<script>
  // Station météo Oryx (jumeau numérique). Mêmes valeurs que
  // `curl <site>/meteo`, calculées sur ce téléphone.
  import { station, CHALEUR } from '../lib/twin.js';

  let { now } = $props();

  const m = $derived(station(now));
  const hm = (s) =>
    new Date(s * 1000).toLocaleTimeString('fr-FR', { timeZone: 'Africa/Windhoek', hour: '2-digit', minute: '2-digit' });
  const v = (x) => x.toFixed(1).replace('.', ',');
</script>

<section class="card" aria-label="Station Oryx">
  <div class="chead {m.heat === 2 ? 'c-coral' : 'c-teal'}">
    <span class="lbl">Station Oryx · météo</span>
    <span class="mono" style="font-size:12px;font-weight:600">{m.heat === 2 ? 'ATT.' : `chaleur ${CHALEUR[m.heat]}`}</span>
  </div>
  <div class="hero">
    <div><span class="lbl">Air</span><span class="big" style="display:block">{v(m.air)}<small>°</small></span></div>
    <div class="mm mono">
      <span>max {v(m.max)}° · {hm(m.maxAt)}</span>
      <span>min {v(m.min)}° · {hm(m.minAt)}</span>
    </div>
  </div>
  <div class="tiles">
    <div class="tile"><span class="ico i2" aria-hidden="true"><svg width="22" height="22" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2.2" stroke-linecap="round" stroke-linejoin="round"><path d="M3 20h18M7 20a5 5 0 0 1 10 0M12 8V4M5 12 3.5 10.5M19 12l1.5-1.5"/></svg></span><div><span class="lbl">Sol</span><span class="mid">{v(m.sol)}<small>°</small></span></div></div>
    <div class="tile"><span class="ico i3" aria-hidden="true"><svg width="22" height="22" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2.2" stroke-linecap="round" stroke-linejoin="round"><path d="M12 3c4 5 6 8 6 11a6 6 0 0 1-12 0c0-3 2-6 6-11z"/></svg></span><div><span class="lbl">Humidité</span><span class="mid">{m.hum}<small> %</small></span></div></div>
    <div class="tile"><span class="ico i4" aria-hidden="true"><svg width="22" height="22" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2.2" stroke-linecap="round" stroke-linejoin="round"><path d="M3 9h11a3 3 0 1 0-3-3M3 15h15a3 3 0 1 1-3 3"/></svg></span><div><span class="lbl">Vent {m.dir}</span><span class="mid">{m.wind}<small> km/h</small></span><span class="sub">rafales {m.gust}</span></div></div>
    <div class="tile"><span class="ico i1" aria-hidden="true"><svg width="22" height="22" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2.2" stroke-linecap="round" stroke-linejoin="round"><circle cx="12" cy="13" r="8"/><path d="M12 13l4-4M12 5V3"/></svg></span><div><span class="lbl">Pression</span><span class="mid">{m.press}<small> hPa</small></span><span class="sub">{m.trend > 0 ? '+' : ''}{m.trend} en 3 h</span></div></div>
  </div>
  {#if m.sable.start || m.orage.start}
    <div>
      {#if m.sable.start}
        <div class="row">
          <span class="tag {m.sable.start - now <= 1800 ? 'att' : 'info'}">{m.sable.start - now <= 1800 ? 'DANGER' : 'INFO'}</span>
          <span class="rt"><span class="rm">Vent de sable</span><span class="rd">{now >= m.sable.start ? `en cours jusqu'à ${hm(m.sable.end)}` : `prévu à ${hm(m.sable.start)}`}</span></span>
        </div>
      {/if}
      {#if m.orage.start}
        <div class="row">
          <span class="tag {m.orage.start - now <= 1800 ? 'att' : 'info'}">{m.orage.start - now <= 1800 ? 'DANGER' : 'INFO'}</span>
          <span class="rt"><span class="rm">Orage</span><span class="rd">{now >= m.orage.start ? `en cours jusqu'à ${hm(m.orage.end)}` : `${hm(m.orage.start)} – ${hm(m.orage.end)}`}</span></span>
        </div>
      {/if}
    </div>
  {/if}
  <span class="foot">calculé sur ce téléphone · jumeau {hm(now)}</span>
</section>

<style>
  .hero > div:first-child { display: flex; flex-direction: column; gap: 4px; }
  .mm { display: flex; flex-direction: column; align-items: flex-end; gap: 4px; padding-bottom: 6px; font-size: 13px; color: var(--ink2); }
  .tag { width: 64px; }
</style>

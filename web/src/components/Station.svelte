<script>
  // Station météo Oryx (jumeau numérique). Mêmes valeurs que
  // `curl <site>/meteo`, calculées sur ce téléphone.
  // Vue minimale de test : l'IHM la remplacera par le widget du design.
  import { station, CHALEUR } from '../lib/twin.js';

  let { now } = $props();

  const m = $derived(station(now));
  const hm = (s) =>
    new Date(s * 1000).toLocaleTimeString('fr-FR', { timeZone: 'Africa/Windhoek', hour: '2-digit', minute: '2-digit' });
</script>

<section>
  <h2>Station Oryx <span class:ko={m.heat === 2}>chaleur {CHALEUR[m.heat]}</span></h2>
  <p class="air">{m.air.toFixed(1)} °C</p>
  <p class="muted">min {m.min.toFixed(1)} ° à {hm(m.minAt)} · max {m.max.toFixed(1)} ° à {hm(m.maxAt)}</p>
  <dl>
    <dt>Sol</dt><dd>{m.sol.toFixed(1)} °C</dd>
    <dt>Humidité</dt><dd>{m.hum} %</dd>
    <dt>Vent</dt><dd>{m.wind} km/h {m.dir} · rafales {m.gust}</dd>
    <dt>Pression</dt><dd>{m.press} hPa · {m.trend > 0 ? '+' : ''}{m.trend} en 3 h</dd>
  </dl>
  {#if m.sable.start}
    <p class:ko={m.sable.start - now <= 1800}>
      Vent de sable {now >= m.sable.start ? `en cours jusqu'à ${hm(m.sable.end)}` : `prévu à ${hm(m.sable.start)}`}
    </p>
  {/if}
  {#if m.orage.start}
    <p class:ko={m.orage.start - now <= 1800}>
      Orage {now >= m.orage.start ? `en cours jusqu'à ${hm(m.orage.end)}` : `prévu ${hm(m.orage.start)} – ${hm(m.orage.end)}`}
    </p>
  {/if}
  <p class="note">Mesures calculées sur ce téléphone</p>
</section>

<style>
  h2 { display: flex; justify-content: space-between; font-size: 1.1rem; margin: 16px 0 4px; }
  .ko { color: var(--warn); }
  .air { font-size: 3rem; font-weight: 700; margin: 0; font-variant-numeric: tabular-nums; }
  .muted, .note { color: var(--muted); font-size: 0.9rem; margin: 0 0 8px; }
  dl { display: grid; grid-template-columns: auto 1fr; gap: 6px 16px; margin: 8px 0; }
  dt { color: var(--muted); }
  dd { margin: 0; font-variant-numeric: tabular-nums; }
</style>

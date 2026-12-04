<script>
  // Vue Cockpit (Explorateur). Phase 1 : coquille + température de l'air
  // calculée par le jumeau (même valeur que `curl <site>`).
  import { airTemp } from '../lib/twin.js';
  import { clock, useClock } from '../lib/clock.svelte.js';
  import Sac from '../components/Sac.svelte';

  let { onquit } = $props();
  $effect(useClock);
  const air = $derived(airTemp(clock.now));
</script>

<header>
  <h1>Cockpit</h1>
  <button onclick={onquit} aria-label="Changer de rôle">Rôle</button>
</header>

<section class="tile">
  <span class="label">Air — station Oryx</span>
  <span class="value">{air.toFixed(1)} °C</span>
</section>

<Sac now={clock.now} />

<p class="todo">Alertes, robots : phase 2.</p>

<style>
  header { display: flex; justify-content: space-between; align-items: center; }
  .tile { display: flex; flex-direction: column; padding: 16px; border: 1px solid #333; border-radius: 12px; }
  .label { color: var(--muted); }
  .value { font-size: 3rem; font-weight: 700; font-variant-numeric: tabular-nums; }
  .todo { color: var(--muted); }
</style>

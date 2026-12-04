<script>
  // Vue Cockpit (Explorateur), version de test : station Oryx, bracelet,
  // balises GPS et robots calculés par le jumeau (mêmes valeurs que `curl <site>`).
  import { clock, demo, useClock } from '../lib/clock.svelte.js';
  import Balises from '../components/Balises.svelte';
  import Bracelet from '../components/Bracelet.svelte';
  import Robots from '../components/Robots.svelte';
  import Station from '../components/Station.svelte';

  let { onquit } = $props();
  $effect(useClock);
</script>

<header>
  <h1>Cockpit</h1>
  <button onclick={onquit} aria-label="Changer de rôle">Rôle</button>
</header>

{#if demo}
  <p class="demo">Mode démo : horloge avancée au prochain {demo.kind}</p>
{/if}

<Station now={clock.now} />

<Bracelet now={clock.now} />

<Balises now={clock.now} />

<Robots now={clock.now} />

<style>
  header { display: flex; justify-content: space-between; align-items: center; }
  .demo { color: var(--warn); font-weight: 700; }
</style>

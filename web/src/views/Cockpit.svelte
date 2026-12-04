<script>
  // Vue Cockpit (Explorateur), version de test : station Oryx, bracelet,
  // balises GPS et robots calculés par le jumeau (mêmes valeurs que `curl <site>`),
  // liaison et messages avec le QG en P2P.
  import { clock, demo, useClock } from '../lib/clock.svelte.js';
  import Balises from '../components/Balises.svelte';
  import Bracelet from '../components/Bracelet.svelte';
  import Liaison from '../components/Liaison.svelte';
  import Messages from '../components/Messages.svelte';
  import Robots from '../components/Robots.svelte';
  import Station from '../components/Station.svelte';

  let { onquit } = $props();
  $effect(useClock);
</script>

<header>
  <h1>Cockpit</h1>
  <button onclick={onquit} aria-label="Changer de rôle">Rôle</button>
</header>

<Liaison cible="qg" />

{#if demo}
  <p class="demo">Mode démo : horloge avancée au prochain {demo.kind}</p>
{/if}

<Station now={clock.now} />

<Bracelet now={clock.now} />

<Balises now={clock.now} />

<Robots now={clock.now} />

<Messages destinataire="qg" max={3} />

<style>
  header { display: flex; justify-content: space-between; align-items: center; }
  .demo { color: var(--warn); font-weight: 700; }
</style>

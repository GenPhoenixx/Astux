<script>
  // Vue Cockpit (Explorateur), version de test : station Oryx et balises GPS
  // calculées par le jumeau (mêmes valeurs que `curl <site>`).
  import { clock, useClock } from '../lib/clock.svelte.js';
  import Balises from '../components/Balises.svelte';
  import Station from '../components/Station.svelte';

  let { onquit } = $props();
  $effect(useClock);
</script>

<header>
  <h1>Cockpit</h1>
  <button onclick={onquit} aria-label="Changer de rôle">Rôle</button>
</header>

<Station now={clock.now} />

<Balises now={clock.now} />

<p class="todo">Robots et bracelet : à venir.</p>

<style>
  header { display: flex; justify-content: space-between; align-items: center; }
  .todo { color: var(--muted); }
</style>

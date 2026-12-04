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

<main class="cockpit">
  <header>
    <h1>Cockpit</h1>
    <button onclick={onquit} aria-label="Changer de rôle">Rôle</button>
  </header>

  <div class="liaison"><Liaison cible="qg" /></div>

  {#if demo}
    <p class="demo">Mode démo : horloge avancée au prochain {demo.kind}</p>
  {/if}

  <div class="sections">
    <Station now={clock.now} />
    <Bracelet now={clock.now} />
    <Balises now={clock.now} />
    <Robots now={clock.now} />
    <Messages destinataire="qg" max={3} />
  </div>
</main>

<style>
  .cockpit { padding-top: 24px; }
  header { display: flex; justify-content: space-between; align-items: center; gap: 16px; padding-bottom: 16px; border-bottom: 2px solid var(--fg); }
  h1 { margin: 0; font-size: 36px; line-height: 1; }
  header button { min-height: 44px; border: 2px solid var(--fg); border-radius: 0; color: var(--fg); }
  .liaison { padding: 14px 0; }
  .demo { margin: 0 0 16px; padding: 12px; background: var(--accent); color: var(--fg); font-weight: 700; }
  .sections :global(section) { border-top: 2px solid var(--fg); padding: 0 0 16px; }
  .sections :global(h2) { gap: 12px; margin: 14px 0 8px; font-size: 20px; }
  .sections :global(li) { border-color: #c9c8c2; }
  .sections :global(input) { border-color: var(--fg); border-radius: 0; }
  .sections :global(button.primary) { border: 2px solid var(--fg); border-radius: 0; background: var(--fg); color: var(--bg); }
  .cockpit :global(button:focus-visible), .cockpit :global(input:focus-visible) { outline: 3px solid var(--warn); outline-offset: 3px; }
</style>

<script>
  // Vue Cockpit (Explorateur), au format téléphone : alerte la plus urgente,
  // station Oryx, bracelet, balises GPS et robots calculés par le jumeau
  // (mêmes valeurs que `curl <site>`), messages avec le QG en P2P.
  import { clock, demo, useClock } from '../lib/clock.svelte.js';
  import Alerte from '../components/Alerte.svelte';
  import Balises from '../components/Balises.svelte';
  import Bracelet from '../components/Bracelet.svelte';
  import Liaison from '../components/Liaison.svelte';
  import Messages from '../components/Messages.svelte';
  import Robots from '../components/Robots.svelte';
  import Simulateur from '../components/Simulateur.svelte';
  import Station from '../components/Station.svelte';

  let { onquit } = $props();
  $effect(useClock);

  const heure = $derived(
    new Date(clock.now * 1000).toLocaleTimeString('fr-FR', { timeZone: 'Africa/Windhoek', hour: '2-digit', minute: '2-digit' }),
  );
</script>

<main>
  <header class="entete">
    <div class="titre">
      <span class="lbl">Mission « Seul dans le Namib » · explorateur</span>
      <div class="ligne">
        <h1>Cockpit</h1>
        <span class="mono heure">{heure}</span>
        <button onclick={onquit} aria-label="Changer de rôle">Rôle</button>
      </div>
    </div>
  </header>

  <div class="cartes">
    <Liaison cible="qg" />
    {#if demo.kind}
      <p class="tag info demo">Simulation : prochain {demo.kind}{demo.until ? ', pour tous les écrans' : ''}</p>
    {/if}
    <Alerte now={clock.now} />
    <Station now={clock.now} />
    <Bracelet now={clock.now} />
    <Balises now={clock.now} />
    <Robots now={clock.now} />
    <Messages destinataire="qg" max={3} />
    <Simulateur />
  </div>
</main>

<style>
  main { padding-top: 12px; }
  .titre { flex: 1; }
  .ligne { display: flex; align-items: center; gap: 12px; }
  .ligne h1 { flex: 1; }
  .heure { font-size: 24px; font-weight: 600; }
  .demo { height: auto; padding: 8px 12px; font-size: 13px; justify-content: flex-start; }
</style>

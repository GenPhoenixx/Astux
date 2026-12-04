<script>
  // Vue QG (Star Command), tableau de bord de la maquette design/maquettes/qg.html :
  // alerte la plus urgente, puis une carte par source (messages en P2P,
  // mesures du jumeau numérique).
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

<main class="large">
  <header class="entete">
    <div>
      <span class="lbl">Mission « Seul dans le Namib » · QG</span>
      <h1>Star Command</h1>
    </div>
    <div class="droite">
      <Liaison cible="explorateur" />
      <span class="mono heure">{heure}</span>
    </div>
  </header>

  <div class="cartes">
    <div class="bar">
      <h2>Tableau de bord</h2>
      <div class="bar-r">
        {#if demo.kind}<span class="tag info">simulation · {demo.kind}</span>{/if}
        <span class="sub">mesures simulées par le jumeau numérique</span>
        <button onclick={onquit}>Changer de rôle</button>
      </div>
    </div>

    <Alerte now={clock.now} qg />

    <div class="grille">
      <Messages destinataire="explorateur" max={20} />
      <Station now={clock.now} />
      <Bracelet now={clock.now} />
      <Robots now={clock.now} />
      <Simulateur />
      <Balises now={clock.now} />
    </div>

    <footer class="sub">
      <span><b>Saisies</b> : de navigateur à navigateur</span>
      <span><b>Mesures</b> : jumeau numérique recalculé ici</span>
      <span><b>Serveur</b> : mise en relation et version curl</span>
    </footer>
  </div>
</main>

<style>
  .droite { flex-direction: row !important; flex-wrap: wrap; align-items: center; gap: 10px 24px !important; }
  .heure { font-size: 24px; font-weight: 600; }
  .bar { display: flex; flex-wrap: wrap; justify-content: space-between; align-items: center; gap: 12px 20px; padding: 12px 16px; border-radius: 18px; background: var(--card); box-shadow: var(--ombre); }
  .bar h2 { font-size: 22px; font-weight: 700; }
  .bar-r { display: flex; flex-wrap: wrap; align-items: center; gap: 10px 16px; }
  footer { display: flex; flex-wrap: wrap; gap: 8px 28px; padding-top: 14px; border-top: 1px solid var(--hair); font-size: 15px; }
  footer b { color: var(--ink); }
</style>

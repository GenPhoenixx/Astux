<script>
  import { clock, demo, useClock } from '../lib/clock.svelte.js';
  import { balises, bracelet, ch2019, station } from '../lib/twin.js';
  import Liaison from '../components/Liaison.svelte';
  import Messages from '../components/Messages.svelte';
  import Station from '../components/Station.svelte';
  import Balises from '../components/Balises.svelte';
  import Robots from '../components/Robots.svelte';
  import Bracelet from '../components/Bracelet.svelte';

  let { onquit } = $props();
  let ouvert = $state('messages');

  $effect(useClock);

  const meteo = $derived(station(clock.now));
  const listeBalises = $derived(balises(clock.now));
  const pretes = $derived(listeBalises.filter((b) => b.ok).length);
  const physio = $derived(bracelet(clock.now));
  const sentinelle = $derived(ch2019(clock.now));
  const heure = $derived(new Date(clock.now * 1000).toLocaleTimeString('fr-FR', {
    timeZone: 'Africa/Windhoek', hour: '2-digit', minute: '2-digit', second: '2-digit',
  }));

  function basculer(widget) {
    ouvert = ouvert === widget ? null : widget;
  }
</script>

<main class="qg-view">
  <header class="entete">
    <div>
      <p class="label">Mission « Seul dans le Namib » · QG</p>
      <h1>Star Command</h1>
      <p class="sous-titre mono">{heure} · heure du Namib</p>
    </div>
    <button class="changer" onclick={onquit}>Changer de rôle</button>
  </header>

  <div class="statut"><Liaison cible="explorateur" /></div>
  {#if demo}
    <p class="avis">Mode démo : horloge avancée au prochain {demo.kind}.</p>
  {/if}
  <p class="simulation">Les mesures ci-dessous sont simulées, pas des données réelles.</p>

  {#if sentinelle.serpent.start}
    <section class="alerte" role="status">
      <span class="label">Attention · simulation CH2019</span>
      <strong>Serpent détecté</strong>
      <p>Côté {sentinelle.serpent.cote}, à {Math.round(sentinelle.serpent.dist)} m du camp.</p>
    </section>
  {:else if physio.malaise.start}
    <section class="alerte" role="status">
      <span class="label">Attention · simulation bracelet</span>
      <strong>Malaise suspecté</strong>
      <p>Fréquence cardiaque : {physio.fc} bpm · peau : {physio.peau.toFixed(1)} °C.</p>
    </section>
  {/if}

  <div class="grille">
    <section class:ouverte={ouvert === 'messages'} class="widget">
      <button class="widget-titre" aria-expanded={ouvert === 'messages'} aria-controls="qg-messages" onclick={() => basculer('messages')}>
        <span><span class="label">Liaison directe</span><strong>Messages</strong></span>
        <span class="toggle" aria-hidden="true">{ouvert === 'messages' ? '−' : '+'}</span>
      </button>
      <div id="qg-messages" class="contenu" hidden={ouvert !== 'messages'}>
        <Messages destinataire="explorateur" max={20} />
      </div>
    </section>

    <section class:ouverte={ouvert === 'station'} class="widget">
      <button class="widget-titre" aria-expanded={ouvert === 'station'} aria-controls="qg-station" onclick={() => basculer('station')}>
        <span><span class="label">Station Oryx · météo</span><strong>Conditions du camp</strong></span>
        <span class="valeur mono">{meteo.air.toFixed(1)} °C</span>
        <span class="toggle" aria-hidden="true">{ouvert === 'station' ? '−' : '+'}</span>
      </button>
      {#if ouvert === 'station'}
        <div id="qg-station" class="contenu"><Station now={clock.now} /></div>
      {:else}
        <div id="qg-station" hidden></div>
      {/if}
    </section>

    <section class:ouverte={ouvert === 'balises'} class="widget">
      <button class="widget-titre" aria-expanded={ouvert === 'balises'} aria-controls="qg-balises" onclick={() => basculer('balises')}>
        <span><span class="label">Balises GPS · équipement</span><strong>{pretes === listeBalises.length ? 'Toutes les balises sont prêtes' : 'Équipement à vérifier'}</strong></span>
        <span class:attention={pretes < listeBalises.length} class="valeur mono">{pretes}/{listeBalises.length}</span>
        <span class="toggle" aria-hidden="true">{ouvert === 'balises' ? '−' : '+'}</span>
      </button>
      {#if ouvert === 'balises'}
        <div id="qg-balises" class="contenu"><Balises now={clock.now} /></div>
      {:else}
        <div id="qg-balises" hidden></div>
      {/if}
    </section>

    <section class:ouverte={ouvert === 'robots'} class="widget">
      <button class="widget-titre" aria-expanded={ouvert === 'robots'} aria-controls="qg-robots" onclick={() => basculer('robots')}>
        <span><span class="label">CH2019 · QrX16</span><strong>Robots</strong></span>
        <span class="toggle" aria-hidden="true">{ouvert === 'robots' ? '−' : '+'}</span>
      </button>
      {#if ouvert === 'robots'}
        <div id="qg-robots" class="contenu"><Robots now={clock.now} /></div>
      {:else}
        <div id="qg-robots" hidden></div>
      {/if}
    </section>

    <section class:ouverte={ouvert === 'bracelet'} class="widget">
      <button class="widget-titre" aria-expanded={ouvert === 'bracelet'} aria-controls="qg-bracelet" onclick={() => basculer('bracelet')}>
        <span><span class="label">Bracelet physio</span><strong>Explorateur</strong></span>
        <span class="valeur mono">{physio.fc} bpm</span>
        <span class="toggle" aria-hidden="true">{ouvert === 'bracelet' ? '−' : '+'}</span>
      </button>
      {#if ouvert === 'bracelet'}
        <div id="qg-bracelet" class="contenu"><Bracelet now={clock.now} /></div>
      {:else}
        <div id="qg-bracelet" hidden></div>
      {/if}
    </section>
  </div>

  <footer>
    <p>Messages : synchronisation entre navigateurs · mesures : jumeau numérique.</p>
    <p>Carte, tâches et check-list partagée : pas encore disponibles.</p>
  </footer>
</main>

<style>
  :global(body:has(.qg-view)) { background: #e4e3dd; color-scheme: light; }
  :global(#app:has(.qg-view)) { max-width: 1440px; padding: 0; }
  .qg-view {
    --fg: #121212; --muted: #4a4a46; --accent: #f25c05; --warn: #a63a00;
    min-height: 100dvh; padding: clamp(20px, 3vw, 40px); color: var(--fg);
    background: #f3f3f0; font-family: 'IBM Plex Sans Condensed', 'Arial Narrow', system-ui, sans-serif;
  }
  .entete { display: flex; flex-wrap: wrap; align-items: end; justify-content: space-between; gap: 16px; padding-bottom: 16px; border-bottom: 2px solid #121212; }
  .label { display: block; color: #4a4a46; font-size: 12px; font-weight: 700; letter-spacing: .12em; text-transform: uppercase; }
  h1 { margin: 4px 0; font-size: clamp(32px, 5vw, 48px); line-height: 1; }
  p { margin: 0; }
  .mono { font-family: 'IBM Plex Mono', ui-monospace, monospace; font-variant-numeric: tabular-nums; }
  .sous-titre { color: #4a4a46; font-size: 14px; }
  .changer { min-height: 44px; border: 2px solid #121212; border-radius: 0; color: #121212; background: transparent; }
  .statut { padding: 14px 0; }
  .simulation { color: #4a4a46; font-size: 14px; margin-bottom: 20px; }
  .avis { color: #a63a00; font-weight: 700; margin-bottom: 8px; }
  .alerte { padding: 16px; background: #f25c05; margin-bottom: 20px; }
  .alerte .label { color: #121212; }
  .alerte strong { display: block; font-size: 32px; }
  .grille { display: grid; grid-template-columns: repeat(auto-fit, minmax(min(360px, 100%), 1fr)); gap: 20px 28px; align-items: start; }
  .widget { min-width: 0; border-top: 2px solid #121212; border-bottom: 1px solid #c9c8c2; }
  .widget.ouverte { grid-column: 1 / -1; }
  .widget-titre { display: flex; width: 100%; align-items: center; gap: 12px; text-align: left; min-height: 72px; padding: 10px 0; border: 0; border-radius: 0; color: #121212; }
  .widget-titre > span:first-child { flex: 1; min-width: 0; }
  .widget-titre strong { display: block; font-size: 20px; }
  .valeur { font-size: 20px; white-space: nowrap; }
  .attention { color: #a63a00; }
  .toggle { display: grid; place-items: center; flex: none; width: 32px; height: 32px; border: 2px solid #121212; font-size: 22px; line-height: 1; }
  .ouverte .toggle { background: #121212; color: #f3f3f0; }
  .contenu:not([hidden]) { padding: 4px 0 16px; border-top: 1px solid #c9c8c2; }
  footer { margin-top: 32px; padding-top: 12px; border-top: 2px solid #121212; color: #4a4a46; font-size: 14px; }
  footer p + p { margin-top: 4px; }
  button:focus-visible { outline: 3px solid #a63a00; outline-offset: 3px; }
  @media (max-width: 600px) {
    .qg-view { padding: 20px 16px; }
    .grille { grid-template-columns: 1fr; gap: 8px; }
    .valeur { font-size: 17px; }
  }
</style>

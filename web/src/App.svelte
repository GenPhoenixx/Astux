<script>
  // Choix du rôle (Explorateur / QG) + routage léger. Les vues secondaires
  // seront chargées via import() dynamique en phase 2 (budget mémoire).
  import Cockpit from './views/Cockpit.svelte';
  import StarCommand from './views/StarCommand.svelte';

  let role = $state(localStorage.getItem('role'));

  function choose(r) {
    role = r;
    if (r) localStorage.setItem('role', r);
    else localStorage.removeItem('role');
  }
</script>

{#if role === 'explorateur'}
  <Cockpit onquit={() => choose(null)} />
{:else if role === 'qg'}
  <StarCommand onquit={() => choose(null)} />
{:else}
  <main class="choice">
    <h1>Cockpit Explorateur</h1>
    <p>Mission « Seul dans le Namib ». Qui êtes-vous&nbsp;?</p>
    <button class="primary" onclick={() => choose('explorateur')}>Explorateur</button>
    <button onclick={() => choose('qg')}>QG — Star Command</button>
  </main>
{/if}

<style>
  .choice { display: flex; flex-direction: column; gap: 16px; padding-top: 20vh; }
  p { color: var(--muted); margin: 0 0 16px; }
</style>

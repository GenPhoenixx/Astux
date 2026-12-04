<script>
  // Choix du rôle (Explorateur / QG) et du code mission + routage léger. Les
  // vues secondaires seront chargées via import() dynamique en phase 2 (budget
  // mémoire). La salle P2P est ouverte dès qu'un rôle est choisi.
  import { codeInitial, normaliserCode, quitter, rejoindre, ROLES } from './lib/p2p.svelte.js';
  import Cockpit from './views/Cockpit.svelte';
  import StarCommand from './views/StarCommand.svelte';

  const roleInitial = localStorage.getItem('role');
  let role = $state(roleInitial);
  let code = $state(codeInitial());
  if (ROLES.includes(roleInitial)) rejoindre(codeInitial(), roleInitial);

  function choose(r) {
    role = r;
    if (r) {
      code = normaliserCode(code) || codeInitial();
      localStorage.setItem('role', r);
      rejoindre(code, r);
    } else {
      localStorage.removeItem('role');
      quitter();
    }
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
    <label>
      Code mission
      <input bind:value={code} maxlength="32" autocomplete="off" autocapitalize="off" spellcheck="false" />
    </label>
    <p class="note">Explorateur et QG doivent avoir le même code : il relie les deux appareils et chiffre la mise en relation.</p>
    <button class="primary" onclick={() => choose('explorateur')}>Explorateur</button>
    <button onclick={() => choose('qg')}>QG — Star Command</button>
  </main>
{/if}

<style>
  .choice { display: flex; flex-direction: column; gap: 16px; padding-top: clamp(40px, 12vh, 120px); }
  h1 { margin: 0; padding-bottom: 16px; border-bottom: 2px solid var(--fg); font-size: clamp(32px, 8vw, 44px); line-height: 1.05; }
  p { color: var(--muted); margin: 0; }
  label { display: grid; gap: 6px; font-size: 15px; font-weight: 700; letter-spacing: .08em; text-transform: uppercase; }
  input {
    min-height: 56px; padding: 0 12px; font: 18px/1.4 'IBM Plex Mono', ui-monospace, monospace;
    color: var(--fg); background: transparent; border: 2px solid var(--fg); border-radius: 0;
    text-transform: none; letter-spacing: normal;
  }
  .note { font-size: 0.9rem; margin-bottom: 8px; }
  button { border: 2px solid var(--fg); border-radius: 0; color: var(--fg); font-weight: 700; text-align: left; }
  button.primary { background: var(--fg); color: var(--bg); }
  button:focus-visible, input:focus-visible { outline: 3px solid var(--warn); outline-offset: 3px; }
</style>

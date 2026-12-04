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
  <main class="accueil">
    <header class="entete">
      <div>
        <span class="lbl">Mission « Seul dans le Namib »</span>
        <h1>Cockpit Explorateur</h1>
      </div>
    </header>
    <section class="card">
      <div class="chead c-sky"><span class="lbl">Rejoindre la mission</span></div>
      <label class="champ">
        <span class="lbl">Code mission</span>
        <input bind:value={code} maxlength="32" autocomplete="off" autocapitalize="off" spellcheck="false" class="mono" />
      </label>
      <p class="sub">Explorateur et QG doivent avoir le même code : il relie les deux appareils et chiffre la mise en relation.</p>
      <p>Qui êtes-vous&nbsp;?</p>
      <button class="primary" onclick={() => choose('explorateur')}>Explorateur <span aria-hidden="true">→</span></button>
      <button onclick={() => choose('qg')}>QG — Star Command <span aria-hidden="true">→</span></button>
    </section>
  </main>
{/if}

<style>
  .accueil { padding-top: clamp(24px, 10vh, 100px); }
  .champ { display: flex; flex-direction: column; gap: 6px; }
  .accueil button { display: flex; justify-content: space-between; align-items: center; min-height: 52px; font-size: 17px; }
</style>
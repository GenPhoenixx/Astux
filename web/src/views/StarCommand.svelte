<script>
  // Vue QG « Star Command ». Phase 2 : vigilance, alertes non acquittées,
  // messages et check-list en direct via Yjs (P2P).
  let { onquit } = $props();
</script>

<header>
  <h1>Star Command</h1>
  <button onclick={onquit} aria-label="Changer de rôle">Rôle</button>
</header>
<p>Suivi de l'explorateur : phase 2 (synchronisation P2P).</p>

<style>
  header { display: flex; justify-content: space-between; align-items: center; }
  p { color: var(--muted); }
</style>

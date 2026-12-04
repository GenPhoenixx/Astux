<script>
  // Vue QG « Star Command », version de test : présence de l'explorateur et
  // messages en P2P. À venir : alertes non acquittées, check-list de sortie
  // en direct (Yjs) et widgets du jumeau (voir design/maquettes/qg.html).
  import Liaison from '../components/Liaison.svelte';
  import Messages from '../components/Messages.svelte';

  let { onquit } = $props();
</script>

<header>
  <h1>Star Command</h1>
  <button onclick={onquit} aria-label="Changer de rôle">Rôle</button>
</header>

<Liaison cible="explorateur" />

<Messages destinataire="explorateur" max={20} />

<footer>
  <p><b>Saisies</b> : de navigateur à navigateur</p>
  <p><b>Mesures</b> : jumeau numérique recalculé ici</p>
  <p><b>Serveur</b> : mise en relation et version curl</p>
</footer>

<style>
  header { display: flex; justify-content: space-between; align-items: center; }
  footer { margin-top: 32px; padding-top: 8px; border-top: 1px solid #333; color: var(--muted); font-size: 0.85rem; }
  footer p { margin: 4px 0; }
</style>

<script>
  // Bandeau d'alerte du haut de page (cockpit et QG) : l'alerte la plus
  // urgente calculée par le jumeau, mêmes règles que les alertes de curl.
  import { bracelet, ch2019, station } from '../lib/twin.js';

  let { now, qg = false } = $props();

  const hm = (s) =>
    new Date(s * 1000).toLocaleTimeString('fr-FR', { timeZone: 'Africa/Windhoek', hour: '2-digit', minute: '2-digit' });

  const alerte = $derived.by(() => {
    const c = ch2019(now), p = bracelet(now), m = station(now);
    const s = m.sable, o = m.orage;
    if (c.serpent.start)
      return { k: 'Robot CH2019', t: 'Danger', titre: 'Serpent', texte: `Détecté côté ${c.serpent.cote}, à ${Math.round(c.serpent.dist)} m du camp.` };
    if (p.malaise.start)
      return { k: 'Bracelet physio', t: 'Danger', titre: 'Malaise', texte: `FC ${p.fc} bpm, peau ${p.peau.toFixed(1)} °C. ${qg ? "Contacter l'explorateur." : 'Ombre, eau, prévenir le QG.'}` };
    if (s.start && s.start - now <= 1800)
      return { k: 'Station Oryx', t: 'Danger', titre: 'Vent de sable', texte: now >= s.start ? `En cours, rafales ${m.gust} km/h, fin vers ${hm(s.end)}.` : `Dans ${Math.ceil((s.start - now) / 60)} min : s'abriter dans la tente.` };
    if (o.start && o.start - now <= 1800)
      return { k: 'Station Oryx', t: 'Danger', titre: 'Orage', texte: now >= o.start ? `En cours jusqu'à ${hm(o.end)}.` : `Imminent (${hm(o.start)}) : rentrer au camp.` };
    if (m.heat === 2 || p.risque === 2)
      return { k: 'Risque coup de chaleur', t: 'Attention', titre: 'Élevé', texte: `Air ${m.air.toFixed(1)} °C. Rester à l'ombre et boire 0,5 L par heure.` };
    return null;
  });
</script>

{#if alerte}
  <section class="alerte" role="status">
    <div class="al-top"><span class="al-k">{alerte.k}</span><span class="al-t mono">{alerte.t.toUpperCase()}</span></div>
    <strong>{alerte.titre}</strong>
    <p>{alerte.texte}</p>
  </section>
{/if}

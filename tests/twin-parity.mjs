// Génère les valeurs de référence du jumeau JS pour le test de parité Go.
// Usage (depuis la racine) : node tests/twin-parity.mjs
// Écrit server/twin/testdata/parity.json (à committer : go test s'en sert sans Node).
import { writeFileSync } from 'node:fs';
import { fileURLToPath } from 'node:url';
import { airTemp, balises, station, ch2019, qrx16, bracelet, prochain, DEMOS } from '../web/src/lib/twin.js';

// 1 500 instants : 2 jours complets à pas irrégulier + quelques cas limites.
const start = Date.UTC(2026, 11, 3, 0, 0, 0) / 1000; // 3 déc. 2026 00:00 UTC
const instants = [0, 1, 9, 10, 11, 86399, 86400, -1, -3600, 2 ** 31 - 1];
for (let i = 0; instants.length < 1000; i++) instants.push(start + i * 173 + (i % 7));
// + 500 instants sur 30 jours, pour croiser des orages et des vents de sable.
for (let i = 0; i < 500; i++) instants.push(start + i * 5183 + (i % 13) * 60);

// + pour chaque événement du mode démo, 4 instants pris dedans (début, milieu, fin).
for (const kind of DEMOS) {
  for (let i = 0, t = start; i < 4; i++) {
    const s = prochain(kind, t);
    instants.push(s, s + 300, s + 599);
    t = s + 1;
  }
}

const cases = instants.map((t) => ({
  t,
  air: airTemp(t),
  balises: balises(t),
  station: station(t),
  ch2019: ch2019(t),
  qrx16: qrx16(t),
  bracelet: bracelet(t),
  demo: Object.fromEntries(DEMOS.map((k) => [k, prochain(k, t)])),
}));
const out = fileURLToPath(new URL('../server/twin/testdata/parity.json', import.meta.url));
writeFileSync(out, JSON.stringify(cases) + '\n');
const n = (f) => cases.filter(f).length;
console.log(`${cases.length} instants écrits dans ${out}`);
console.log(`  serpent en cours : ${n((c) => c.ch2019.serpent.start)}, malaise : ${n((c) => c.bracelet.malaise.start)},` +
  ` QrX16 en mission : ${n((c) => c.qrx16.etat !== 'camp')}, CH2019 en recharge : ${n((c) => c.ch2019.etat === 'recharge')}`);

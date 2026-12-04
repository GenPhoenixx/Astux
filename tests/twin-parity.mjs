// Génère les valeurs de référence du jumeau JS pour le test de parité Go.
// Usage (depuis la racine) : node tests/twin-parity.mjs
// Écrit server/twin/testdata/parity.json (à committer : go test s'en sert sans Node).
import { writeFileSync } from 'node:fs';
import { fileURLToPath } from 'node:url';
import { airTemp, balises, station } from '../web/src/lib/twin.js';

// 1 500 instants : 2 jours complets à pas irrégulier + quelques cas limites.
const start = Date.UTC(2026, 11, 3, 0, 0, 0) / 1000; // 3 déc. 2026 00:00 UTC
const instants = [0, 1, 9, 10, 11, 86399, 86400, -1, -3600, 2 ** 31 - 1];
for (let i = 0; instants.length < 1000; i++) instants.push(start + i * 173 + (i % 7));
// + 500 instants sur 30 jours, pour croiser des orages et des vents de sable.
for (let i = 0; i < 500; i++) instants.push(start + i * 5183 + (i % 13) * 60);

const cases = instants.map((t) => ({ t, air: airTemp(t), balises: balises(t), station: station(t) }));
const out = fileURLToPath(new URL('../server/twin/testdata/parity.json', import.meta.url));
writeFileSync(out, JSON.stringify(cases) + '\n');
console.log(`${cases.length} instants écrits dans ${out}`);

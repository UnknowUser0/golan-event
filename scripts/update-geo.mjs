// Rebuilds apps/web/src/lib/server/data/countries.json from CountriesNow
// (https://github.com/MartinsOnuoha/countriesNowAPI). Run: npm run geo:update
// The app never calls that API at runtime; it only reads the committed snapshot.
import { mkdirSync, writeFileSync } from 'node:fs';

const res = await fetch('https://countriesnow.space/api/v0.1/countries');
if (!res.ok) throw new Error(`CountriesNow answered ${res.status}`);
const { error, data } = await res.json();
if (error || !Array.isArray(data) || data.length < 100) throw new Error('unexpected CountriesNow response');

const out = {};
for (const { country, cities } of [...data].sort((a, b) => a.country.localeCompare(b.country))) {
	const list = [...new Set((cities ?? []).map((c) => String(c).trim()).filter(Boolean))].sort((a, b) => a.localeCompare(b));
	if (country && list.length) out[country.trim()] = list;
}
const file = new URL('../apps/web/src/lib/server/data/countries.json', import.meta.url);
mkdirSync(new URL('.', file), { recursive: true });
writeFileSync(file, JSON.stringify(out));
console.log(`${Object.keys(out).length} countries, ${Object.values(out).reduce((n, c) => n + c.length, 0)} cities`);

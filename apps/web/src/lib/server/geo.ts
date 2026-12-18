// Country and city lists. The snapshot is rebuilt with `npm run geo:update`
// (scripts/update-geo.mjs); nothing here calls CountriesNow at runtime.
import data from './data/countries.json';

const geo = data as Record<string, string[]>;
export const countries = Object.keys(geo);
export const citiesOf = (country: string) => geo[country] ?? [];

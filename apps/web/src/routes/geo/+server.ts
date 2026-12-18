import { json } from '@sveltejs/kit';
import { citiesOf } from '#lib/server/geo.ts';
import type { RequestHandler } from './$types';

// Cities of one country, loaded when a person picks it (the full list is ~1 MB).
export const GET: RequestHandler = ({ url }) =>
	json(citiesOf(url.searchParams.get('negara') ?? ''), { headers: { 'cache-control': 'public, max-age=86400' } });

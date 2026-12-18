<script lang="ts">
	import { onMount } from 'svelte';
	import Select from '@golan/ui/Select.svelte';
	// Country, then the cities of that country. Posts `country` and `city`.
	let { countries, country = $bindable(''), city = $bindable('') }: { countries: string[]; country?: string; city?: string } = $props();
	let cities = $state<string[]>([]);
	let loading = $state(false);

	async function load(c: string) {
		cities = [];
		if (!c) return;
		loading = true;
		try {
			cities = await (await fetch(`/geo?negara=${encodeURIComponent(c)}`)).json();
		} finally {
			loading = false;
		}
	}
	// A saved country (after a failed submit, or on the profile) needs its cities again; fetch only runs in the browser.
	onMount(() => { if (country) load(country); });
</script>

<div class="field">
	<label for="country">Negara</label>
	<Select id="country" name="country" required options={countries} bind:value={country} placeholder="Pilih negara" onchange={(c) => { city = ''; load(c); }} />
</div>
<div class="field">
	<label for="city">Kota</label>
	<Select id="city" name="city" required options={cities} bind:value={city} placeholder={!country ? 'Pilih negara dulu' : loading ? 'Memuat kota…' : 'Pilih kota'} />
</div>

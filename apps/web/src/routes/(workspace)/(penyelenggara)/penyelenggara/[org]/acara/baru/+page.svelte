<script lang="ts">
	import EventFields from '#lib/components/EventFields.svelte';
	let { form } = $props();
</script>

<svelte:head><title>Buat acara — Golan Event</title></svelte:head>

<h1>Buat acara</h1>
<form class="card" method="POST">
	<EventFields ev={form?.ev as never} />
	<button class="btn">Simpan draf</button>
</form>

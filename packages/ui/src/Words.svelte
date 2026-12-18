<script lang="ts">
	// Headline that rises word by word on load. Pure CSS (no JS), so it also works
	// during server render; screen readers get the plain text.
	let { text }: { text: string } = $props();
</script>

<span class="sr-only">{text}</span>
<span class="words" aria-hidden="true">{#each text.split(' ') as w, i}<span class="w"><span style="--i:{i}">{w}</span></span>{' '}{/each}</span>

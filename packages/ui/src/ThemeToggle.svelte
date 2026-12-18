<script lang="ts">
	import { onMount } from 'svelte';
	import Icon from './Icon.svelte';
	import { currentTheme, toggleTheme } from './theme';
	let dark = $state(false);
	onMount(() => (dark = currentTheme() === 'dark'));
</script>

<button
	type="button" class="theme" aria-pressed={dark}
	aria-label={dark ? 'Ganti ke mode terang' : 'Ganti ke mode gelap'}
	onclick={async (e) => (dark = (await toggleTheme(e.currentTarget)) === 'dark')}
>
	<span class="i sun" class:off={dark}><Icon name="sun" size={20} /></span>
	<span class="i moon" class:off={!dark}><Icon name="moon" size={20} /></span>
</button>

<style>
	.theme {
		position: relative; width: 44px; height: 44px; border-radius: 50%; border: 1px solid var(--color-border);
		background: var(--color-surface); color: var(--color-text); cursor: pointer; padding: 0; flex: none;
		transition: transform var(--duration-base) var(--ease-out), background var(--duration-base);
	}
	.theme:hover { transform: rotate(18deg); }
	.theme:active { transform: scale(0.92); }
	.i { position: absolute; inset: 0; display: grid; place-items: center; transition: transform 0.45s var(--ease-out), opacity 0.3s; }
	.i.off { opacity: 0; transform: rotate(-90deg) scale(0.4); }
	.moon.off { transform: rotate(90deg) scale(0.4); }
</style>

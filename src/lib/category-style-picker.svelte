<script lang="ts">
	import Icon from '@solairefr/gosvelte-front/ui/icon.svelte';
	import { t } from '@solairefr/gosvelte-front/i18n/i18n.svelte.js';
	import {
		CATEGORY_COLOR_PRESETS,
		CATEGORY_ICON_CHOICES,
		registerCategoryIcons
	} from '$lib/category-style';

	interface Props {
		icon: string;
		color: string;
		usedIcons?: ReadonlyMap<string, string>;
		usedColors?: ReadonlyMap<string, string>;
	}

	let { icon = $bindable(), color = $bindable(), usedIcons, usedColors }: Props = $props();

	registerCategoryIcons();
</script>

<div class="picker" style:--selected-color={color}>
	<div class="picker-group">
		<span class="picker-label">{t('topics.style.icon')}</span>
		<div class="icon-grid">
			{#each CATEGORY_ICON_CHOICES as choice (choice)}
				{@const usedBy = usedIcons?.get(choice)}
				<button
					type="button"
					class="icon-option"
					class:active={icon === choice}
					disabled={Boolean(usedBy)}
					title={usedBy ? t('topics.style.usedBy', { label: usedBy }) : choice}
					aria-label={usedBy ? t('topics.style.usedBy', { label: usedBy }) : choice}
					aria-pressed={icon === choice}
					onclick={() => (icon = choice)}
				>
					<Icon name={choice} />
				</button>
			{/each}
			<input
				type="text"
				class="emoji-input"
				bind:value={icon}
				maxlength="32"
				aria-label={t('topics.style.customIcon')}
				placeholder="😀"
			/>
		</div>
	</div>

	<div class="picker-group">
		<span class="picker-label">{t('topics.style.color')}</span>
		<div class="color-row">
			{#each CATEGORY_COLOR_PRESETS as preset (preset)}
				{@const usedBy = usedColors?.get(preset.toLowerCase())}
				<button
					type="button"
					class="color-swatch"
					class:active={color.toLowerCase() === preset}
					style:background={preset}
					disabled={Boolean(usedBy)}
					title={usedBy ? t('topics.style.usedBy', { label: usedBy }) : preset}
					aria-label={usedBy ? t('topics.style.usedBy', { label: usedBy }) : preset}
					aria-pressed={color.toLowerCase() === preset}
					onclick={() => (color = preset)}
				></button>
			{/each}
			<label class="color-custom" title={t('topics.style.customColor')}>
				<input type="color" bind:value={color} aria-label={t('topics.style.customColor')} />
			</label>
		</div>
	</div>
</div>

<style>
	.picker {
		display: flex;
		flex-direction: column;
		gap: var(--space-3);
		padding: var(--space-3);
		border: 1px solid var(--border);
		border-radius: var(--radius);
		background: var(--surface);
	}

	.picker-group {
		display: flex;
		flex-direction: column;
		gap: var(--space-2);
	}

	.picker-label {
		font-size: var(--font-size-xs);
		font-weight: 600;
		color: var(--muted);
		text-transform: uppercase;
		letter-spacing: 0.03em;
	}

	.icon-grid {
		display: flex;
		flex-wrap: wrap;
		align-items: center;
		gap: var(--space-1);
	}

	.icon-option {
		display: inline-flex;
		align-items: center;
		justify-content: center;
		width: 32px;
		height: 32px;
		padding: 0;
		border: 1px solid var(--border);
		border-radius: var(--radius);
		background: var(--bg);
		color: var(--text);
		cursor: pointer;
		transition:
			border-color var(--duration-fast) var(--ease),
			background var(--duration-fast) var(--ease),
			color var(--duration-fast) var(--ease);
	}

	.icon-option:hover:not(:disabled) {
		border-color: var(--selected-color);
	}

	.icon-option.active {
		border-color: var(--selected-color);
		background: color-mix(in srgb, var(--selected-color) 14%, var(--bg));
		color: var(--selected-color);
	}

	.icon-option:disabled {
		opacity: 0.28;
		cursor: not-allowed;
	}

	.emoji-input {
		width: 56px;
		height: 32px;
		padding: 0 var(--space-2);
		text-align: center;
	}

	.color-row {
		display: flex;
		flex-wrap: wrap;
		align-items: center;
		gap: var(--space-2);
	}

	.color-swatch {
		width: 24px;
		height: 24px;
		padding: 0;
		border: 2px solid transparent;
		border-radius: 50%;
		cursor: pointer;
		transition: transform var(--duration-fast) var(--ease);
	}

	.color-swatch:hover:not(:disabled) {
		transform: scale(1.1);
	}

	.color-swatch.active {
		outline: 2px solid var(--text);
		outline-offset: 2px;
	}

	.color-swatch:disabled {
		opacity: 0.24;
		cursor: not-allowed;
	}

	.color-custom {
		display: inline-flex;
		align-items: center;
	}

	.color-custom input[type='color'] {
		width: 28px;
		height: 28px;
		padding: 2px;
		border-radius: var(--radius);
		cursor: pointer;
	}
</style>

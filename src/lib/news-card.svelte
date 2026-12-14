<script lang="ts">
	import type { News } from '$generated/api';
	import Icon from '@solairefr/gosvelte-front/ui/icon.svelte';
	import { i18n, t } from '@solairefr/gosvelte-front/i18n/i18n.svelte.js';
	import { resolveCategoryStyle, type ResolvedCategoryStyle } from '$lib/category-style';

	interface Props {
		news: News;
		/** Clic sur l'étoile : le parent appelle l'API et remplace la news */
		ontoggle: (news: News) => void;
		/** Affiche le jour de la news (liste qui mélange plusieurs jours : favoris) */
		showDay?: boolean;
		firstView?: boolean;
		categoryStyles?: ReadonlyMap<string, ResolvedCategoryStyle>;
	}

	let { news, ontoggle, showDay = false, firstView = false, categoryStyles }: Props = $props();

	let expanded = $state(false);

	const categories = $derived(news.categories.split(',').filter(Boolean));
	const primaryCategory = $derived(categories[0] ?? '');
	const extraCategories = $derived(categories.slice(1));
	const primaryStyle = $derived(
		primaryCategory ? resolveCategoryStyle(primaryCategory, categoryStyles) : undefined
	);
	const day = $derived(new Date(`${news.day}T00:00`).toLocaleDateString(i18n.locale));
	const sourceDomain = $derived.by(() => {
		try {
			return new URL(news.link).hostname.replace(/^www\./i, '');
		} catch (err) {
			console.warn('Invalid news link URL:', news.link, err);
			return '';
		}
	});
	const showDomain = $derived(
		Boolean(sourceDomain) && !news.source.toLowerCase().includes(sourceDomain.toLowerCase())
	);
</script>

{#snippet favoriteButton()}
	{@const label = t(news.favorite ? 'favorites.remove' : 'favorites.add', { title: news.title })}
	<button
		type="button"
		class="fav"
		class:on={news.favorite}
		title={label}
		aria-label={label}
		aria-pressed={news.favorite}
		onclick={() => ontoggle(news)}
	>
		<svg viewBox="1 1 22 21" aria-hidden="true">
			<path d="M12 2l3.1 6.3 6.9 1-5 4.9 1.2 6.8L12 17.8 5.8 21l1.2-6.8-5-4.9 6.9-1z" />
		</svg>
	</button>
{/snippet}

<article
	class="news"
	class:first-view={firstView}
	class:has-category={Boolean(primaryCategory && primaryStyle)}
	style:--card-accent={primaryStyle?.configured ? primaryStyle.color : undefined}
>
	{#if primaryCategory && primaryStyle}
		<aside
			class="category-side"
			class:styled={primaryStyle.configured}
			style:--cat-color={primaryStyle.color}
		>
			{@render favoriteButton()}
			<span class="side-icon" aria-hidden="true"><Icon name={primaryStyle.icon} /></span>
			<span class="side-name">{primaryCategory}</span>
		</aside>
	{:else}
		{@render favoriteButton()}
	{/if}

	<div class="card-body">
		<header>
			<h2><a href={news.link} target="_blank" rel="noopener noreferrer">{news.title}</a></h2>
		</header>
		<div class="meta">
			<span class="source-origin">
				<Icon name="globe" />
				<span class="source-name">{news.source}</span>
				{#if showDomain}
					<span class="source-domain">({sourceDomain})</span>
				{/if}
			</span>
			{#if showDay}
				<span aria-hidden="true">·</span>
				<span>{day}</span>
			{/if}
			{#if news.description}
				<button
					type="button"
					class="desc-toggle"
					class:expanded
					aria-expanded={expanded}
					title={t(expanded ? 'news.hideDescription' : 'news.showDescription')}
					aria-label={t(expanded ? 'news.hideDescription' : 'news.showDescription')}
					onclick={() => (expanded = !expanded)}
				>
					<Icon name="chevron" />
				</button>
			{/if}
		</div>
		{#if news.description}
			<div class="description-wrap" class:expanded>
				<div class="description-inner">
					<p class="description">{news.description}</p>
				</div>
			</div>
		{/if}
		{#if extraCategories.length > 0}
			<p class="categories">
				{#each extraCategories as category (category)}
					{@const catStyle = resolveCategoryStyle(category, categoryStyles)}
					<span
						class="tag category"
						class:styled={catStyle.configured}
						style:--cat-color={catStyle.color}
					>
						<span class="tag-icon" aria-hidden="true"><Icon name={catStyle.icon} /></span>
						<span>{category}</span>
					</span>
				{/each}
			</p>
		{/if}
	</div>
</article>

<style>
	.news {
		position: relative;
		display: flex;
		align-items: stretch;
		overflow: hidden;
		background: var(--bg);
		border: 1px solid var(--border);
		border-left: 4px solid var(--card-accent, var(--info));
		border-radius: var(--radius);
		box-shadow: 0 1px 3px rgb(0 0 0 / 0.07), 0 1px 2px rgb(0 0 0 / 0.04);
	}

	.category-side {
		--cat-color: var(--muted);
		position: relative;
		flex: none;
		width: 100px;
		display: flex;
		flex-direction: column;
		align-items: center;
		justify-content: center;
		gap: var(--space-1);
		padding: var(--space-4) var(--space-2) var(--space-3);
		text-align: center;
		border-right: 1px solid var(--border);
		background: var(--surface);
	}

	.category-side.styled {
		border-right-color: color-mix(in srgb, var(--cat-color) 24%, var(--border));
		background: color-mix(in srgb, var(--cat-color) 10%, var(--surface));
	}

	.side-icon {
		--icon-size: 1.85rem;
		display: inline-flex;
		align-items: center;
		justify-content: center;
		font-size: 1.6rem;
		line-height: 1;
		color: var(--cat-color);
	}

	.side-name {
		font-size: var(--font-size-xs);
		font-weight: 600;
		line-height: 1.2;
		color: var(--text);
		overflow-wrap: anywhere;
	}

	.card-body {
		flex: 1;
		min-width: 0;
		padding: var(--space-3) var(--space-4);
	}

	header {
		padding-right: 0;
	}

	.news:not(.has-category) header {
		padding-right: var(--space-6);
	}

	h2 {
		margin: 0;
		font-size: 1.2rem;
		font-weight: 600;
		line-height: 1.35;
		letter-spacing: -0.01em;
		overflow-wrap: break-word;
	}

	.news.first-view h2,
	.news.first-view .description {
		font-weight: 700;
	}

	.fav {
		position: absolute;
		top: 0;
		right: 0;
		z-index: 1;
		display: flex;
		align-items: center;
		justify-content: center;
		margin: 0;
		padding: 0 3px;
		border: 0;
		border-left: 1px solid var(--border);
		border-bottom: 1px solid var(--border);
		border-radius: 0 0 0 var(--radius);
		background: rgb(0 0 0 / 0.04);
		color: var(--muted);
		cursor: pointer;
		transition:
			background var(--duration-fast) var(--ease),
			color var(--duration-fast) var(--ease);
	}

	.fav svg {
		display: block;
		width: 12px;
		height: 12px;
		fill: none;
		stroke: currentColor;
		stroke-width: 1.8;
		stroke-linejoin: round;
	}

	.category-side.styled .fav {
		border-color: color-mix(in srgb, var(--cat-color) 24%, var(--border));
	}

	.fav:hover {
		background: rgb(0 0 0 / 0.09);
		color: var(--text);
	}

	.fav.on,
	.fav.on:hover {
		color: var(--warning);
	}

	.fav.on svg {
		fill: currentColor;
	}

	h2 a {
		color: var(--text);
		text-decoration: none;
		text-underline-offset: 3px;
		transition: color var(--duration-fast) var(--ease);
	}

	h2 a:hover,
	h2 a:focus-visible {
		color: var(--info);
		text-decoration: underline;
	}

	.meta {
		display: flex;
		flex-wrap: wrap;
		align-items: center;
		gap: var(--space-1) var(--space-2);
		margin: var(--space-1) 0 0;
		color: var(--muted);
		font-size: var(--font-size-xs);
	}

	.source-origin {
		--icon-size: 1em;
		display: inline-flex;
		align-items: center;
		gap: var(--space-1);
		font-size: var(--font-size-sm);
		color: var(--text);
	}

	.source-origin :global(.icon) {
		color: var(--info);
	}

	.source-name {
		font-weight: 600;
	}

	.source-domain {
		color: var(--muted);
		font-weight: 400;
	}

	.desc-toggle {
		display: none;
		align-items: center;
		justify-content: center;
		margin-left: auto;
		width: 26px;
		height: 26px;
		padding: 0;
		border: 1px solid var(--border);
		border-radius: 50%;
		background: var(--surface);
		color: var(--muted);
		cursor: pointer;
		transition:
			background var(--duration-fast) var(--ease),
			color var(--duration-fast) var(--ease);
	}

	.desc-toggle :global(.icon) {
		--icon-size: 0.95rem;
		transform: rotate(90deg);
		transition: transform var(--duration) var(--ease);
	}

	.desc-toggle.expanded :global(.icon) {
		transform: rotate(-90deg);
	}

	.desc-toggle:hover,
	.desc-toggle:focus-visible {
		background: var(--bg);
		color: var(--text);
	}

	.description {
		margin: var(--space-2) 0 0;
		line-height: 1.45;
	}

	.categories {
		display: flex;
		flex-wrap: wrap;
		align-items: center;
		gap: var(--space-1) var(--space-2);
		margin: var(--space-2) 0 0;
		font-size: var(--font-size-xs);
	}

	.tag {
		background: var(--surface);
		border: 1px solid var(--border);
		border-radius: var(--radius-lg);
		padding: 2px var(--space-2);
		color: var(--text);
	}

	.category {
		--cat-color: var(--muted);
		display: inline-flex;
		align-items: center;
		gap: var(--space-1);
	}

	.category.styled {
		background: color-mix(in srgb, var(--cat-color) 11%, var(--surface));
		border-color: color-mix(in srgb, var(--cat-color) 38%, var(--border));
	}

	.tag-icon {
		--icon-size: 1.05em;
		display: inline-flex;
		align-items: center;
		color: var(--cat-color);
	}

	@media (max-width: 640px) {
		.news {
			display: grid;
			grid-template-columns: auto 1fr;
			padding-bottom: var(--space-3);
		}

		.category-side {
			width: 86px;
			padding: var(--space-3) var(--space-2) var(--space-2);
			border-bottom: 1px solid var(--border);
			border-bottom-right-radius: var(--radius);
		}

		.category-side.styled {
			border-bottom-color: color-mix(in srgb, var(--cat-color) 24%, var(--border));
		}

		.side-icon {
			--icon-size: 1.45rem;
			font-size: 1.3rem;
		}

		.card-body {
			display: contents;
		}

		header {
			grid-column: 1 / -1;
			align-self: center;
			padding: var(--space-2) var(--space-3);
		}

		.news:not(.has-category) header {
			padding-right: calc(var(--icon-button) + var(--space-2));
		}

		.news.has-category header {
			grid-column: 2;
		}

		h2 {
			font-size: var(--font-size-lg);
			line-height: 1.3;
		}

		.meta,
		.categories {
			grid-column: 1 / -1;
			margin: 0;
			padding: var(--space-2) var(--space-3) 0;
		}

		.desc-toggle {
			display: inline-flex;
		}

		.description-wrap {
			grid-column: 1 / -1;
			display: grid;
			grid-template-rows: 0fr;
			opacity: 0;
			transition:
				grid-template-rows var(--duration) var(--ease),
				opacity var(--duration-fast) var(--ease);
		}

		.description-wrap.expanded {
			grid-template-rows: 1fr;
			opacity: 1;
		}

		.description-inner {
			overflow: hidden;
			min-height: 0;
		}

		.description {
			margin: 0;
			padding: var(--space-2) var(--space-3) 0;
		}
	}
</style>

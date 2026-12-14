<script lang="ts">
	import { onMount, untrack } from 'svelte';
	import { Api, type CategoryStyle, type News, type NewsDay } from '$generated/api';
	import Alert from '@solairefr/gosvelte-front/ui/alert.svelte';
	import Button from '@solairefr/gosvelte-front/ui/button.svelte';
	import Text from '@solairefr/gosvelte-front/ui/text.svelte';
	import RequireAuth from '@solairefr/gosvelte-front/auth/require-auth.svelte';
	import { t } from '@solairefr/gosvelte-front/i18n/i18n.svelte.js';
	import { buildCategoryStyleMap } from '$lib/category-style';
	import NewsCard from '$lib/news-card.svelte';
	import NewsDayPicker from '$lib/news-day-picker.svelte';

	const SECTIONS = ['generales', 'tech'] as const;

	let days = $state<NewsDay[]>([]);
	let day = $state('');
	let items = $state<News[]>([]);
	let styles = $state<CategoryStyle[]>([]);
	let unseenIds = $state<Set<number>>(new Set());
	let firstViewIds = $state<Set<number>>(new Set());
	let loading = $state(true);
	let error = $state('');
	let latestLoadRequest = 0;
	let latestMarkRequest = 0;

	const categoryStyles = $derived(
		buildCategoryStyleMap(
			styles,
			items.flatMap((item) => item.categories.split(',').filter(Boolean))
		)
	);

	const groupedSections = $derived.by(() => {
		const groups: Array<{ section: (typeof SECTIONS)[number]; items: News[] }> = [];
		for (const key of SECTIONS) {
			const matching = items.filter((item) => (item.section === 'tech' ? 'tech' : 'generales') === key);
			if (matching.length > 0) {
				groups.push({ section: key, items: matching });
			}
		}
		return groups;
	});

	function errorText(err: unknown): string {
		return err instanceof Error ? err.message : String(err);
	}

	async function loadDay(selected: string): Promise<void> {
		const requestId = ++latestLoadRequest;
		loading = true;
		error = '';
		try {
			const response = await Api.ListNews({ day: selected });
			if (requestId !== latestLoadRequest) return;
			firstViewIds = new Set();
			unseenIds = new Set(response.unseen_ids ?? []);
			items = response.items ?? [];
		} catch (err) {
			if (requestId !== latestLoadRequest) return;
			error = t('news.loadFailed', { error: errorText(err) });
			console.error('Error loading news:', err);
		} finally {
			if (requestId === latestLoadRequest) loading = false;
		}
	}

	async function markDisplayedAsSeen(newsIds: number[]): Promise<void> {
		const requestId = ++latestMarkRequest;
		try {
			const updatedDays = await Api.MarkNewsSeen({ news_ids: newsIds });
			if (requestId !== latestMarkRequest) return;
			days = updatedDays ?? [];
		} catch (err) {
			if (requestId !== latestMarkRequest) return;
			error = t('news.markSeenFailed', { error: errorText(err) });
			console.error('Error marking news as seen:', err);
		}
	}

	$effect(() => {
		if (loading) return;
		const currentItems = items;
		const currentUnseen = untrack(() => unseenIds);
		const newlyDisplayed = currentItems.filter((item) => currentUnseen.has(item.id)).map((item) => item.id);
		if (newlyDisplayed.length === 0) return;

		untrack(() => {
			const nextUnseen = new Set(unseenIds);
			const nextFirstView = new Set(firstViewIds);
			for (const id of newlyDisplayed) {
				nextUnseen.delete(id);
				nextFirstView.add(id);
			}
			unseenIds = nextUnseen;
			firstViewIds = nextFirstView;
		});
		void markDisplayedAsSeen(newlyDisplayed);
	});

	async function toggle(news: News) {
		error = '';
		try {
			const updated = await Api.ToggleFavorite(news.id);
			items = items.map((n) => (n.id === updated.id ? updated : n));
		} catch (err) {
			error = t('favorites.toggleFailed', { error: errorText(err) });
			console.error('Error toggling favorite:', err);
		}
	}

	async function refreshNews(): Promise<void> {
		loading = true;
		error = '';
		const [daysResult, stylesResult] = await Promise.allSettled([
			Api.ListNewsDays(),
			Api.ListCategoryStyles()
		]);
		if (stylesResult.status === 'fulfilled') {
			styles = stylesResult.value ?? [];
		} else {
			console.error('Error loading category styles:', stylesResult.reason);
		}
		if (daysResult.status === 'fulfilled') {
			days = daysResult.value ?? [];
		} else {
			error = t('news.loadFailed', { error: errorText(daysResult.reason) });
			console.error('Error loading news days:', daysResult.reason);
		}
		const targetDay = days.some((item) => item.day === day) ? day : (days[0]?.day ?? '');
		day = targetDay;
		if (!targetDay) {
			loading = false;
			return;
		}
		await loadDay(targetDay);
	}

	onMount(refreshNews);
</script>

<!-- Titre et description de la page : +page.ts (SEO, cf. App.PageData) -->

<RequireAuth role="basic-user">
	<div class="container">
		<header>
			<div class="title-row">
				<span
					class="total-count"
					title={t('news.count', { count: items.length })}
					aria-label={t('news.count', { count: items.length })}
				>{items.length}</span>
				<h1>{t('news.title')}</h1>
				<span class="refresh-action">
					<Button
						icon="refresh"
						variant="ghost"
						title={t('common.refresh')}
						{loading}
						onclick={refreshNews}
					/>
				</span>
			</div>
		</header>

		{#if error}<Alert>{error}</Alert>{/if}

		{#if days.length}
			<div class="filters">
				<NewsDayPicker {days} bind:value={day} onchange={loadDay} />
			</div>

			<div class="groups">
				{#each groupedSections as group (group.section)}
					<fieldset class="group">
						<legend class="group-header">
							<h2>{t(`news.sections.${group.section}`)}</h2>
							<span class="group-count">{group.items.length}</span>
						</legend>
						<div class="list">
							{#each group.items as news (news.id)}
								<NewsCard
									{news}
									ontoggle={toggle}
									firstView={firstViewIds.has(news.id)}
									{categoryStyles}
								/>
							{:else}
								{#if !loading}<Text variant="muted">{t('news.empty')}</Text>{/if}
							{/each}
						</div>
					</fieldset>
				{:else}
					{#if !loading}<Text variant="muted">{t('news.empty')}</Text>{/if}
				{/each}
			</div>
		{:else if !loading}
			<p>{t('news.noDays')} <a href="/journal">{t('journal.title')}</a>.</p>
		{/if}
	</div>
</RequireAuth>

<style>
	header {
		margin-bottom: var(--space-4);
	}

	.title-row {
		display: flex;
		align-items: center;
		gap: var(--space-2);
	}

	.total-count {
		display: inline-flex;
		align-items: center;
		justify-content: center;
		min-width: 1.8em;
		padding: 2px var(--space-2);
		border-radius: 999px;
		background: var(--surface);
		border: 1px solid var(--border);
		color: var(--muted);
		font-size: var(--font-size-xs);
		font-weight: 600;
	}

	.title-row h1 {
		margin: 0;
	}

	.refresh-action {
		margin-left: auto;
	}

	.filters {
		margin-bottom: var(--space-4);
	}

	.groups {
		display: flex;
		flex-direction: column;
		gap: var(--space-6);
	}

	.group {
		margin: 0;
		min-width: 0;
		background: transparent;
		border: 0;
		border-top: 2px solid color-mix(in srgb, var(--text) 18%, var(--border));
		padding: var(--space-3) 0 0;
	}

	.group-header {
		margin-left: var(--space-2);
		padding: 0 var(--space-2);
		color: var(--text);
		font-size: var(--font-size-xs);
		font-weight: 700;
		letter-spacing: 0.05em;
		text-transform: uppercase;
	}

	.group-header h2 {
		display: inline;
		margin: 0;
		font-size: inherit;
		font-weight: inherit;
		vertical-align: middle;
	}

	.group-count {
		display: inline-flex;
		align-items: center;
		justify-content: center;
		min-width: 1.6em;
		margin-left: var(--space-1);
		padding: 0 6px;
		border-radius: 999px;
		background: var(--surface);
		border: 1px solid var(--border);
		color: var(--muted);
		font-size: 0.9em;
		font-weight: 600;
		vertical-align: middle;
	}

	.list {
		display: flex;
		flex-direction: column;
		gap: var(--space-2);
	}
</style>

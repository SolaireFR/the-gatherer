<script lang="ts">
	import { onMount } from 'svelte';
	import { Api, type TopicInfo } from '$generated/api';
	import Alert from '@solairefr/gosvelte-front/ui/alert.svelte';
	import Button from '@solairefr/gosvelte-front/ui/button.svelte';
	import Icon from '@solairefr/gosvelte-front/ui/icon.svelte';
	import Text from '@solairefr/gosvelte-front/ui/text.svelte';
	import RequireAuth from '@solairefr/gosvelte-front/auth/require-auth.svelte';
	import { t } from '@solairefr/gosvelte-front/i18n/i18n.svelte.js';
	import {
		buildUsedStyleMaps,
		DEFAULT_CATEGORY_COLOR,
		DEFAULT_CATEGORY_ICON,
		pickUnusedStyle,
		registerCategoryIcons
	} from '$lib/category-style';
	import CategoryStylePicker from '$lib/category-style-picker.svelte';

	type Kind = 'tech' | 'category' | 'exclude';

	interface KindSection {
		kind: Kind;
		icon: string;
	}

	const SECTIONS: readonly KindSection[] = [
		{ kind: 'tech', icon: 'sparkles' },
		{ kind: 'category', icon: 'grid' },
		{ kind: 'exclude', icon: 'shield' }
	];

	registerCategoryIcons();

	let topics = $state<TopicInfo[]>([]);
	let labels = $state<Record<Kind, string>>({ tech: '', category: '', exclude: '' });
	let newCategoryIcon = $state(DEFAULT_CATEGORY_ICON);
	let newCategoryColor = $state('#2563eb');
	let showNewStylePicker = $state(false);
	let editingTopicId = $state<number | null>(null);
	let editIcon = $state(DEFAULT_CATEGORY_ICON);
	let editColor = $state(DEFAULT_CATEGORY_COLOR);
	let savingStyle = $state(false);
	let loading = $state(true);
	let saving = $state<Kind | ''>('');
	let deletingId = $state<number | null>(null);
	let error = $state('');
	let success = $state('');

	const topicsByKind = $derived<Record<Kind, TopicInfo[]>>({
		tech: topics.filter((topic) => topic.kind === 'tech'),
		category: topics.filter((topic) => topic.kind === 'category'),
		exclude: topics.filter((topic) => topic.kind === 'exclude')
	});

	const editingTopic = $derived(
		editingTopicId === null ? null : (topics.find((topic) => topic.id === editingTopicId) ?? null)
	);
	const newStyleMaps = $derived(buildUsedStyleMaps(topicsByKind.category));
	const editStyleMaps = $derived(buildUsedStyleMaps(topicsByKind.category, editingTopicId));

	function syncNextUnusedStyle(): void {
		const next = pickUnusedStyle(topicsByKind.category);
		newCategoryIcon = next.icon;
		newCategoryColor = next.color;
	}

	function errorText(err: unknown): string {
		return err instanceof Error ? err.message : String(err);
	}

	async function loadTopics(): Promise<void> {
		loading = true;
		try {
			topics = (await Api.ListTopics()) ?? [];
			syncNextUnusedStyle();
		} catch (err) {
			error = t('topics.loadFailed', { error: errorText(err) });
			console.error('Error loading topics:', err);
		} finally {
			loading = false;
		}
	}

	async function addTopic(event: SubmitEvent, kind: Kind): Promise<void> {
		event.preventDefault();
		saving = kind;
		error = success = '';
		try {
			const topic = await Api.CreateTopic({
				label: labels[kind],
				kind,
				icon: kind === 'category' ? newCategoryIcon : '',
				color: kind === 'category' ? newCategoryColor : ''
			});
			topics = [...topics, topic];
			labels[kind] = '';
			if (kind === 'category') {
				showNewStylePicker = false;
				syncNextUnusedStyle();
			}
			success = t('topics.added', { label: topic.label });
		} catch (err) {
			error = t('topics.saveFailed', { error: errorText(err) });
			console.error('Error adding topic:', err);
		} finally {
			saving = '';
		}
	}

	function startEditStyle(topic: TopicInfo): void {
		if (editingTopicId === topic.id) {
			editingTopicId = null;
			return;
		}
		editingTopicId = topic.id;
		editIcon = topic.icon || DEFAULT_CATEGORY_ICON;
		editColor = topic.color || DEFAULT_CATEGORY_COLOR;
	}

	async function saveTopicStyle(): Promise<void> {
		if (!editingTopic) return;
		savingStyle = true;
		error = success = '';
		try {
			const updated = await Api.UpdateTopicStyle(editingTopic.id, {
				icon: editIcon,
				color: editColor
			});
			topics = topics.map((item) => (item.id === updated.id ? updated : item));
			editingTopicId = null;
			syncNextUnusedStyle();
			success = t('topics.style.updated', { label: updated.label });
		} catch (err) {
			error = t('topics.saveFailed', { error: errorText(err) });
			console.error('Error updating category style:', err);
		} finally {
			savingStyle = false;
		}
	}

	async function removeTopic(topic: TopicInfo): Promise<void> {
		deletingId = topic.id;
		error = success = '';
		try {
			await Api.DeleteTopic(topic.id);
			topics = topics.filter((item) => item.id !== topic.id);
			if (editingTopicId === topic.id) {
				editingTopicId = null;
			}
			if (topic.kind === 'category') {
				syncNextUnusedStyle();
			}
			success = t('topics.deleted', { label: topic.label });
		} catch (err) {
			error = t('topics.deleteFailed', { error: errorText(err) });
			console.error('Error deleting topic:', err);
		} finally {
			deletingId = null;
		}
	}

	onMount(loadTopics);
</script>

<!-- Titre et description de la page : +page.ts (SEO, cf. App.PageData) -->

<RequireAuth role="basic-user">
	<div class="container">
		<header class="page-header">
			<h1>{t('topics.title')}</h1>
			<Text variant="muted">{t('topics.intro')}</Text>
		</header>

		<Alert type="success" message={success} />
		{#if error}<Alert>{error}</Alert>{/if}

		<div class="sections">
			{#each SECTIONS as section (section.kind)}
				{@const items = topicsByKind[section.kind]}
				<section class="card {section.kind}">
					<div class="card-header">
						<span class="icon-badge" aria-hidden="true">
							<Icon name={section.icon} />
						</span>
						<div class="card-heading">
							<div class="title-row">
								<h2>{t(`topics.${section.kind}.title`)}</h2>
								<span class="count">{items.length}</span>
							</div>
							<Text variant="muted">{t(`topics.${section.kind}.hint`)}</Text>
						</div>
					</div>

					<form class="add-form" onsubmit={(event) => addTopic(event, section.kind)}>
						<label class="sr-only" for="label-{section.kind}">{t('topics.label')}</label>
						<input
							id="label-{section.kind}"
							bind:value={labels[section.kind]}
							placeholder={t(`topics.${section.kind}.placeholder`)}
							required
							maxlength="100"
						/>
						{#if section.kind === 'category'}
							<button
								type="button"
								class="btn btn-secondary style-toggle"
								aria-expanded={showNewStylePicker}
								title={t('topics.style.toggle')}
								aria-label={t('topics.style.toggle')}
								onclick={() => (showNewStylePicker = !showNewStylePicker)}
							>
								<span class="style-preview-dot" style:background={newCategoryColor}></span>
								<span style:color={newCategoryColor} class="inline-icon">
									<Icon name={newCategoryIcon} />
								</span>
							</button>
						{/if}
						<Button
							submit
							icon="plus"
							label={t('topics.add')}
							variant="primary"
							loading={saving === section.kind}
						/>
					</form>

					{#if section.kind === 'category' && showNewStylePicker}
						<CategoryStylePicker
							bind:icon={newCategoryIcon}
							bind:color={newCategoryColor}
							usedIcons={newStyleMaps.usedIcons}
							usedColors={newStyleMaps.usedColors}
						/>
					{/if}

					{#if items.length > 0}
						<ul class="chips">
							{#each items as topic (topic.id)}
								{@const isCategory = section.kind === 'category'}
								{@const chipColor = isCategory ? topic.color || DEFAULT_CATEGORY_COLOR : ''}
								<li
									class="chip"
									class:editing={isCategory && editingTopicId === topic.id}
									style:--chip-accent={chipColor || undefined}
								>
									{#if isCategory}
										<button
											type="button"
											class="chip-main"
											onclick={() => startEditStyle(topic)}
											title={t('topics.style.editTitle', { label: topic.label })}
										>
											<span class="chip-icon" style:color={chipColor} aria-hidden="true">
												<Icon name={topic.icon || DEFAULT_CATEGORY_ICON} />
											</span>
											<span>{topic.label}</span>
										</button>
									{:else}
										<span>{topic.label}</span>
									{/if}
									<button
										type="button"
										class="remove-btn"
										disabled={deletingId === topic.id}
										title={t('topics.deleteName', { label: topic.label })}
										aria-label={t('topics.deleteName', { label: topic.label })}
										onclick={() => removeTopic(topic)}
									>×</button>
								</li>
							{/each}
						</ul>
					{:else if !loading}
						<p class="empty-state">{t(`topics.${section.kind}.empty`)}</p>
					{/if}

					{#if section.kind === 'category' && editingTopic}
						<div class="style-editor">
							<div class="editor-header">
								<span class="editor-title">{t('topics.style.editTitle', { label: editingTopic.label })}</span>
								<span
									class="chip preview-chip"
									style:--chip-accent={editColor}
								>
									<span class="chip-icon" style:color={editColor} aria-hidden="true">
										<Icon name={editIcon || DEFAULT_CATEGORY_ICON} />
									</span>
									<span>{editingTopic.label}</span>
								</span>
							</div>
							<CategoryStylePicker
								bind:icon={editIcon}
								bind:color={editColor}
								usedIcons={editStyleMaps.usedIcons}
								usedColors={editStyleMaps.usedColors}
							/>
							<div class="editor-actions">
								<Button
									label={t('common.cancel')}
									variant="secondary"
									onclick={() => (editingTopicId = null)}
								/>
								<Button
									label={t('topics.style.save')}
									variant="primary"
									loading={savingStyle}
									onclick={saveTopicStyle}
								/>
							</div>
						</div>
					{/if}
				</section>
			{/each}
		</div>
	</div>
</RequireAuth>

<style>
	.page-header {
		margin-bottom: var(--space-5);
	}

	.sections {
		display: flex;
		flex-direction: column;
		gap: var(--space-4);
	}

	.card {
		--accent: var(--info);
		background: var(--bg);
		border: 1px solid var(--border);
		border-left: 4px solid var(--accent);
		border-radius: var(--radius-lg);
		padding: var(--space-5);
		display: flex;
		flex-direction: column;
		gap: var(--space-4);
	}

	.card.tech {
		--accent: var(--success);
	}

	.card.category {
		--accent: var(--info);
	}

	.card.exclude {
		--accent: var(--danger);
	}

	.card-header {
		display: flex;
		align-items: flex-start;
		gap: var(--space-3);
	}

	.icon-badge {
		flex: none;
		display: inline-flex;
		align-items: center;
		justify-content: center;
		width: 38px;
		height: 38px;
		border-radius: var(--radius);
		background: color-mix(in srgb, var(--accent) 12%, var(--bg));
		color: var(--accent);
	}

	.card-heading {
		flex: 1;
		min-width: 0;
	}

	.title-row {
		display: flex;
		align-items: center;
		gap: var(--space-2);
		margin-bottom: var(--space-1);
	}

	h2 {
		margin: 0;
		font-size: var(--font-size-lg);
		font-weight: 600;
	}

	.count {
		display: inline-flex;
		align-items: center;
		justify-content: center;
		min-width: 1.6em;
		padding: 1px var(--space-2);
		border-radius: 999px;
		background: var(--surface);
		border: 1px solid var(--border);
		color: var(--muted);
		font-size: var(--font-size-xs);
		font-weight: 600;
	}

	.add-form {
		display: flex;
		gap: var(--space-2);
	}

	.add-form input {
		flex: 1;
		min-width: 0;
	}

	.style-toggle {
		padding: var(--space-2) var(--space-3);
	}

	.style-preview-dot {
		width: 10px;
		height: 10px;
		border-radius: 50%;
	}

	.inline-icon {
		display: inline-flex;
		align-items: center;
	}

	.chips {
		display: flex;
		flex-wrap: wrap;
		gap: var(--space-2);
		margin: 0;
		padding: 0;
		list-style: none;
	}

	.chip {
		display: inline-flex;
		align-items: center;
		gap: var(--space-1);
		padding: var(--space-1) var(--space-2) var(--space-1) var(--space-3);
		border-radius: 999px;
		border: 1px solid color-mix(in srgb, var(--chip-accent, var(--accent)) 28%, var(--border));
		background: color-mix(in srgb, var(--chip-accent, var(--accent)) 8%, var(--surface));
		font-size: var(--font-size-sm);
		line-height: 1.3;
	}

	.chip.editing {
		outline: 2px solid var(--chip-accent, var(--info));
		outline-offset: 1px;
	}

	.chip-main {
		display: inline-flex;
		align-items: center;
		gap: var(--space-1);
		padding: 0;
		border: 0;
		background: transparent;
		color: inherit;
		font: inherit;
		cursor: pointer;
	}

	.chip-icon {
		--icon-size: 1.05em;
		display: inline-flex;
		align-items: center;
	}

	.remove-btn {
		display: inline-flex;
		align-items: center;
		justify-content: center;
		width: 20px;
		height: 20px;
		padding: 0;
		border: 0;
		border-radius: 50%;
		background: transparent;
		color: var(--muted);
		font: inherit;
		font-size: 1.15em;
		line-height: 1;
		cursor: pointer;
		transition:
			background var(--duration-fast) var(--ease),
			color var(--duration-fast) var(--ease);
	}

	.remove-btn:hover:not(:disabled),
	.remove-btn:focus-visible {
		background: color-mix(in srgb, var(--danger) 14%, transparent);
		color: var(--danger);
	}

	.remove-btn:disabled {
		opacity: 0.45;
		cursor: not-allowed;
	}

	.style-editor {
		display: flex;
		flex-direction: column;
		gap: var(--space-3);
		padding: var(--space-4);
		border: 1px solid var(--border);
		border-radius: var(--radius);
		background: var(--bg);
	}

	.editor-header {
		display: flex;
		flex-wrap: wrap;
		align-items: center;
		justify-content: space-between;
		gap: var(--space-2);
	}

	.editor-title {
		font-weight: 600;
		font-size: var(--font-size-sm);
	}

	.preview-chip {
		padding-right: var(--space-3);
	}

	.editor-actions {
		display: flex;
		justify-content: flex-end;
		gap: var(--space-2);
	}

	.empty-state {
		margin: 0;
		padding: var(--space-3) var(--space-4);
		border: 1px dashed var(--border);
		border-radius: var(--radius);
		background: var(--surface);
		color: var(--muted);
		font-size: var(--font-size-sm);
	}

	@media (max-width: 640px) {
		.card {
			padding: var(--space-4);
		}

		.add-form {
			flex-wrap: wrap;
		}

		.add-form input {
			flex-basis: 100%;
		}
	}
</style>
